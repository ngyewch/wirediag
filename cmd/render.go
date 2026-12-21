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

	"github.com/d2lang/d2/d2compiler"
	"github.com/d2lang/d2/d2format"
	"github.com/d2lang/d2/d2graph"
	"github.com/d2lang/d2/d2layouts/d2dagrelayout"
	"github.com/d2lang/d2/d2lib"
	"github.com/d2lang/d2/d2oracle"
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

	g, _, err := d2compiler.Compile("main.d2", strings.NewReader(""), nil)
	if err != nil {
		return err
	}

	if definition.Layout != nil {
		if definition.Layout.Direction != "" {
			g, err = d2oracle.Set(g, nil, "direction", nil, new(definition.Layout.Direction))
			if err != nil {
				return err
			}
		}
		if len(definition.Layout.Grid) > 0 {
			g, err = d2oracle.Set(g, nil, "layout", nil, new("grid"))
			if err != nil {
				return err
			}
			/*
				g, err = d2oracle.Set(g, nil, "layout.map", nil, new("|\npreamp preamp\ncDAQ1Mod1 cDAQ1Mod2\n|"))
				if err != nil {
					return err
				}
			*/
		}
	}

	for id, component := range definition.Components {
		componentId := strconv.Quote(id)
		g, _, err = d2oracle.Create(g, nil, componentId)
		if err != nil {
			return err
		}
		if component.Label != "" {
			g, err = d2oracle.Set(g, nil, componentId+".label", nil, new(component.Label))
			if err != nil {
				return err
			}
		}
		componentType := definition.ComponentType(component.Type)
		if componentType == nil {
			return fmt.Errorf("unknown component type: %s", component.Type)
		}
		for _, portLabel := range componentType.PortLabels {
			portId := strings.Join([]string{componentId, strconv.Quote(portLabel)}, ".")
			g, _, err = d2oracle.Create(g, nil, portId)
			if err != nil {
				return err
			}
			g, err = d2oracle.Set(g, nil, portId+".shape", nil, new("port"))
			if err != nil {
				return err
			}
		}
	}

	getEndpointId := func(portSpec *PortSpec) (string, error) {
		if portSpec != nil {
			component := definition.Component(portSpec.ComponentID)
			if component == nil {
				return "", fmt.Errorf("unknown component: %s", portSpec.ComponentID)
			}
			componentType := definition.ComponentType(component.Type)
			if componentType == nil {
				return "", fmt.Errorf("unknown component type: %s", component.Type)
			}
			if !slices.Contains(componentType.PortLabels, portSpec.PortLabel) {
				return "", fmt.Errorf("unknown port label: %s", portSpec.PortLabel)
			}
			return strings.Join([]string{strconv.Quote(portSpec.ComponentID), strconv.Quote(portSpec.PortLabel)}, "."), nil
		}
		uid := uuid.NewV4()
		endPointId := strconv.Quote("unknown-" + uid.String())
		g, _, err = d2oracle.Create(g, nil, endPointId)
		if err != nil {
			return "", err
		}
		g, err = d2oracle.Set(g, nil, endPointId+".label", nil, new("?"))
		if err != nil {
			return "", err
		}
		return endPointId, nil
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
		g, connectionId, err := d2oracle.Create(g, nil, fmt.Sprintf("%s -- %s", sourceEndpointId, targetEndpointId))
		if err != nil {
			return err
		}
		if cable != nil {
			g, err = d2oracle.Set(g, nil, connectionId+".label", nil, new(cable.Type))
			if err != nil {
				return err
			}
		}
	}

	d2Source := d2format.Format(g.AST)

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
