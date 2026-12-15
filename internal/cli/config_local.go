package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"gregal/internal/config"
)

func localConfigCommand(path string, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("gregal config local", flag.ContinueOnError)
	fs.SetOutput(out)
	service := fs.String("service", "halogen", "halogen, ollama, llamacpp, lmstudio or local")
	addr := fs.String("url", "", "local server URL (defaults to the service on this computer)")
	model := fs.String("model", "", "chat model ID; omit to list models without writing anything")
	image := fs.String("image", "", "optional image model ID on the same server")
	profile := fs.String("profile", "", "read a Gregal local connection JSON, then recheck its models")
	export := fs.String("export", "", "save a reusable connection JSON only")
	probe := fs.Bool("probe", false, "test a simulated tool and its result without saving a configuration")
	lang := fs.String("lang", "en", "ca or en")
	var usageErr error
	fs.Usage = func() {
		_, usageErr = fmt.Fprintln(out, "gregal config local [--config FILE] [options]\nCreates a new, keyless local profile. Existing files are never replaced.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usageErr
		}
		return err
	}
	if fs.NArg() > 0 {
		return errors.New("unexpected arguments (see --help)")
	}
	if *lang != "ca" && *lang != "en" {
		return errors.New("use --lang ca or --lang en")
	}
	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	if err := selectLocalProfile(explicit, *profile, service, addr, model, image); err != nil {
		return err
	}
	if err := validateLocalAction(explicit, *model, *export, *probe); err != nil {
		return err
	}
	catalog, err := config.ProbeLocal(context.Background(), *service, *addr)
	if err != nil {
		return err
	}
	if *model == "" {
		return listLocalModels(out, catalog)
	}
	if *probe {
		return reportLocalProbe(out, catalog, *model, *image)
	}
	if *export != "" {
		if err := catalog.WriteProfile(*export, *model, *image); err != nil {
			return err
		}
		path = *export
	} else {
		if path == "" {
			path = config.DefaultPath()
		}
		if err := config.CreateLocalConfig(path, *lang, catalog, *model, *image); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, "Gregal · %s · %s\n", *model, path)
	return err
}

func selectLocalProfile(explicit map[string]bool, path string, service, addr, model, image *string) error {
	if !explicit["profile"] {
		return nil
	}
	for _, key := range []string{"service", "model", "image", "url"} {
		if explicit[key] {
			return errors.New("use --profile without --service, --url, --model or --image")
		}
	}
	p, err := config.ReadLocalProfile(path)
	if err != nil {
		return err
	}
	*service, *addr, *model, *image = p.Service, p.URL, p.Model, p.ImageModel
	return nil
}

func validateLocalAction(explicit map[string]bool, model, export string, probe bool) error {
	if explicit["export"] && (probe || export == "") {
		return errors.New("provide a path for --export and run --probe separately")
	}
	if model == "" && (probe || explicit["export"] || explicit["image"]) {
		return errors.New("select a chat model with --model or --profile")
	}
	return nil
}

func listLocalModels(out io.Writer, catalog config.LocalSetup) error {
	if len(catalog.Models) == 0 {
		return errors.New("no chat or image models available")
	}
	for _, m := range catalog.Models {
		if _, err := fmt.Fprintf(out, "%s\t%s\n", m.Kind, m.ID); err != nil {
			return err
		}
	}
	return nil
}

func reportLocalProbe(out io.Writer, catalog config.LocalSetup, model, image string) error {
	if _, err := catalog.Profile(model, image); err != nil {
		return err
	}
	report, err := catalog.ProbeTools(context.Background(), model)
	if err != nil {
		return err
	}
	_, writeErr := fmt.Fprintf(out, "%s · tool=%t · result=%t · recovered=%t · %d requests · %d ms\n", report.Model, report.Tool, report.Followup, report.Recovered, report.Requests, report.ElapsedMS)
	if report.Problem != "" {
		if report.HTTP != 0 {
			return fmt.Errorf("tool check failed (HTTP %d)", report.HTTP)
		}
		return fmt.Errorf("tool check incomplete (%s)", report.Problem)
	}
	return writeErr
}
