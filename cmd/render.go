package main

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"uuid"

	"github.com/d2lang/d2/d2graph"
	"github.com/d2lang/d2/d2layouts/d2dagrelayout"
	"github.com/d2lang/d2/d2lib"
	"github.com/d2lang/d2/d2renderers/d2raster"
	"github.com/d2lang/d2/d2renderers/d2svg"
	"github.com/d2lang/d2/d2themes/d2themescatalog"
	"github.com/d2lang/d2/lib/textmeasure"
	"github.com/goccy/go-yaml"
	"github.com/urfave/cli/v3"
)

func doRender(ctx context.Context, cmd *cli.Command) error {
	inputFile := cmd.StringArg(inputFileArg.Name)
	outputFile := cmd.StringArg(outputFileArg.Name)

	if inputFile == "" {
		return fmt.Errorf("%s not specified", inputFileArg.Name)
	}
	if outputFile == "" {
		ext := filepath.Ext(inputFile)
		outputFile = strings.TrimSuffix(inputFile, ext) + ".svg"
	}
	outputExt := filepath.Ext(outputFile)
	switch outputExt {
	case ".d2":
	case ".png":
	case ".svg":
	default:
		return fmt.Errorf("unsupported output extension: %s", outputExt)
	}

	f, err := os.Open(inputFile)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	yamlDecoder := yaml.NewDecoder(f, yaml.Strict())
	var definition Definition
	err = yamlDecoder.Decode(&definition)
	if err != nil {
		return err
	}

	var sb strings.Builder

	if definition.Layout != nil {
		if definition.Layout.Direction != "" {
			sb.WriteString(fmt.Sprintf("direction: %s\n", definition.Layout.Direction))
		}
		if len(definition.Layout.Grid) > 0 {
			sb.WriteString("layout: grid {\n")
			sb.WriteString("  map: |\n")
			for _, row := range definition.Layout.Grid {
				sb.WriteString(fmt.Sprintf("    %s\n", strings.Join(row, " ")))
			}
			sb.WriteString("  |\n")
			sb.WriteString("}\n")
		}
	}

	for componentId, component := range definition.Components {
		componentType := definition.ComponentType(component.Type)
		if componentType == nil {
			return fmt.Errorf("unknown component type: %s (component ID: %s)", component.Type, componentId)
		}
		if component.Label != "" {
			sb.WriteString(fmt.Sprintf("%q: %q {\n", componentId, component.Label))
		} else {
			sb.WriteString(fmt.Sprintf("%q {\n", componentId))
		}
		for _, portLabel := range componentType.PortLabels {
			sb.WriteString(fmt.Sprintf("  %q: {shape: port}\n", portLabel))
		}
		sb.WriteString("}\n")
	}

	getEndpointId := func(portSpec *PortSpec) (string, error) {
		if portSpec != nil {
			component := definition.Component(portSpec.ComponentID)
			if component == nil {
				return "", fmt.Errorf("unknown component ID: %s", portSpec.ComponentID)
			}
			componentType := definition.ComponentType(component.Type)
			if componentType == nil {
				return "", fmt.Errorf("unknown component type: %s (component ID: %s)", component.Type, portSpec.ComponentID)
			}
			if !slices.Contains(componentType.PortLabels, portSpec.PortLabel) {
				return "", fmt.Errorf("unknown port label: %s (component ID: %s, component type: %s)", portSpec.PortLabel, portSpec.ComponentID, component.Type)
			}
			return strings.Join([]string{strconv.Quote(portSpec.ComponentID), strconv.Quote(portSpec.PortLabel)}, "."), nil
		}

		uid := uuid.NewV4()
		endPointId := "unknown-" + uid.String()
		sb.WriteString(fmt.Sprintf("%q: ?\n", endPointId))
		return strconv.Quote(endPointId), nil
	}

	for _, connection := range definition.Connections {
		var cable *Cable
		if connection.Type != "" {
			cable = definition.Cable(connection.Type)
			if cable == nil {
				return fmt.Errorf("unknown cable type: %s", connection.Type)
			}
		}
		sourceEndpointId, err := getEndpointId(connection.Source)
		if err != nil {
			return err
		}
		targetEndpointId, err := getEndpointId(connection.Target)
		if err != nil {
			return err
		}
		if cable != nil {
			sb.WriteString(fmt.Sprintf("%s -- %s: %q\n", sourceEndpointId, targetEndpointId, connection.Type))
		} else {
			sb.WriteString(fmt.Sprintf("%s -- %s\n", sourceEndpointId, targetEndpointId))
		}
	}

	d2Source := sb.String()

	ruler, err := textmeasure.NewRuler()
	if err != nil {
		return err
	}
	layoutResolver := func(engine string) (d2graph.LayoutGraph, error) {
		return d2dagrelayout.DefaultLayout, nil
	}
	diagram, _, err := d2lib.Compile(ctx, d2Source, &d2lib.CompileOptions{
		LayoutResolver: layoutResolver,
		Ruler:          ruler,
	})

	outputBytes, err := func() ([]byte, error) {
		switch outputExt {
		case ".d2":
			return []byte(d2Source), nil
		case ".png":
			img, err := d2raster.Render(ctx, diagram, &d2raster.RenderOpts{
				ThemeID: &d2themescatalog.NeutralDefault.ID,
			})
			if err != nil {
				return nil, err
			}
			buf := bytes.NewBuffer(nil)
			err = png.Encode(buf, img)
			if err != nil {
				return nil, err
			}
			return buf.Bytes(), nil
		case ".svg":
			return d2svg.Render(diagram, &d2svg.RenderOpts{
				ThemeID: &d2themescatalog.NeutralDefault.ID,
			})
		default:
			return nil, fmt.Errorf("unsupported output extension: %s", outputExt)
		}
	}()
	if err != nil {
		return err
	}

	err = os.WriteFile(outputFile, outputBytes, 0644)
	if err != nil {
		return err
	}

	return nil
}
