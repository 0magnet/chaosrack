package subcmds

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/0magnet/chaosrack/pkg/shader"
)

// shaderCheck is shader info's --check.
var shaderCheck bool

// newShaderCmd is the shader command: what a shader file is, as the rack
// reads it.
func newShaderCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "shader",
		Short: "Look into a shader the rack draws: chaosrack's own, ISF, Shadertoy or a Synesthesia scene",
		Long: `The rack draws a full-screen fragment shader as the Shader model. It reads
its own format, ISF (.fs) and Shadertoy's (.glsl or .frag with a mainImage, or
the JSON Shadertoy exports) and Synesthesia's scenes (SSF: a folder with
main.glsl and scene.json, or a .zip of it). docs/shaders.md tells how to
write one.`,
	}
	info := &cobra.Command{
		Use:   "info FILE|FOLDER",
		Short: "What a shader is: its format, controls, knobs, passes, buffers and what the rack does not take in",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return shaderInfo(args[0])
		},
	}
	info.Flags().BoolVar(&shaderCheck, "check", true, "compile each pass with glslangValidator, where it is installed")
	list := &cobra.Command{
		Use:   "list",
		Short: "The shaders the rack carries",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			for _, n := range shader.BundledNames {
				p, err := shader.Bundled(n)
				if err != nil {
					return err
				}
				fmt.Printf("%-10s %s\n", n, p.Description)
			}
			return nil
		},
	}
	cmd.AddCommand(info, list)
	return cmd
}

// shaderRead reads file, or a carried shader by its name.
func shaderRead(file string) ([]byte, error) {
	b, err := os.ReadFile(file) //nolint:gosec // the file the operator named
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return b, err
	}
	if c, cerr := shader.BundledSource(file); cerr == nil {
		return c, nil
	}
	return nil, err
}

func shaderInfo(file string) error {
	file = shader.SSFFolderMain(file)
	src, err := shaderRead(file)
	if err != nil {
		return err
	}
	p, err := shader.ParseReadingVertex(file, src, os.ReadFile)
	if err != nil {
		return err
	}
	row := func(k, v string) {
		if v != "" {
			fmt.Printf("%-12s %s\n", k, v)
		}
	}
	row("name", p.Name)
	row("format", p.Format.String())
	row("description", p.Description)
	row("credit", p.Credit)
	if len(p.Controls) > 0 {
		fmt.Println("controls")
		for _, ct := range p.Controls {
			fmt.Printf("  %-14s %-7s %s%s\n", ct.Name, ct.Kind, controlRange(ct), controlMotion(ct.Motion))
		}
		slots, left := shader.KnobSlots(p.Controls)
		var knobs []string
		for i, s := range slots {
			knobs = append(knobs, fmt.Sprintf("%c %s", 'a'+i, p.Controls[s.Control].KnobLabel(s.Axis)))
		}
		row("knobs", strings.Join(knobs, ", "))
		if len(left) > 0 {
			row("no knob", strings.Join(left, ", ")+" (keep their defaults)")
		}
	}
	for _, b := range p.Buffers {
		var what []string
		if b.Persistent {
			what = append(what, "persistent")
		}
		if b.Float {
			what = append(what, "float")
		}
		if b.Width != "" || b.Height != "" {
			what = append(what, "width "+orFrame(b.Width)+", height "+orFrame(b.Height))
		}
		row("buffer", b.Name+" "+strings.Join(what, ", "))
	}
	for _, ps := range p.Passes {
		to := "the frame"
		if ps.Target != "" {
			to = ps.Target
		}
		var ins []string
		for _, b := range ps.Bindings {
			in := b.Uniform + " " + b.Texture.String()
			if b.Texture == shader.TextureBuffer {
				in = b.Uniform + " " + b.Buffer
			}
			ins = append(ins, in)
		}
		row("pass", fmt.Sprintf("%s into %s, reading %s", ps.Name, to, orNone(ins)))
	}
	for _, e := range p.Extras {
		row("uniform", fmt.Sprintf("%s, %d float(s), set by script.js or a transition", e.Name, e.Size))
	}
	if p.Script != "" {
		row("script", "script.js, run every frame before the shader")
	}
	for _, n := range p.Notes {
		row("note", n)
	}
	if !shaderCheck {
		return nil
	}
	v := shader.Validator()
	if v == "" {
		row("compiled", "not checked: glslangValidator is not installed")
		return nil
	}
	errs, err := shader.Check(p, v)
	if err != nil {
		return err
	}
	if len(errs) == 0 {
		row("compiled", "every pass, by glslangValidator")
		return nil
	}
	return errors.Join(errs...)
}

func controlRange(c shader.Control) string {
	switch c.Kind {
	case shader.ControlFloat:
		return fmt.Sprintf("%g to %g, default %g", c.Min, c.Max, c.Default)
	case shader.ControlBool:
		return fmt.Sprintf("default %v", c.Default != 0)
	case shader.ControlChoice:
		return strings.Join(c.Choices, " ") + fmt.Sprintf(", default %g", c.Default)
	case shader.ControlColor:
		return fmt.Sprintf("default %v", c.Color)
	case shader.ControlPoint:
		return fmt.Sprintf("%v to %v, default %v", c.PointMin, c.PointMax, c.Point)
	}
	return ""
}

func orFrame(s string) string {
	if s == "" {
		return "the frame's"
	}
	return s
}

func orNone(s []string) string {
	if len(s) == 0 {
		return "nothing of its own"
	}
	return strings.Join(s, ", ")
}

// controlMotion says how an SSF control follows its knob.
func controlMotion(m shader.Motion) string {
	return [...]string{"", ", eased", ", a speed", ", one frame on", ", a smooth bang", ", a counter", ", a counter, eased"}[m]
}
