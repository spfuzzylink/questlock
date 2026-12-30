package main

import (
	"errors"
	"flag"
	"io"
	"os"

	"github.com/spfuzzylink/questlock/semantic"
)

func semanticField(args []string, out, diag io.Writer) error {
	f := flag.NewFlagSet("semantic field", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	example := f.Bool("example", false, "print a synthetic CSV cohort")
	input := f.String("input", "", "complete ordered cohort CSV")
	preflight := f.Bool("preflight", false, "check sample counts before allocating reviews")
	queue := f.Bool("queue", false, "print a blind review queue")
	template := f.Bool("feedback-template", false, "print the private operator form")
	first := f.String("first", "", "first independent review CSV")
	second := f.String("second", "", "second independent review CSV")
	disputes := f.Bool("disputes", false, "print disputed cases for a third reviewer")
	tie := f.String("tie", "", "independent judgment CSV for disputed cases only")
	feedback := f.String("feedback", "", "completed operator CSV for offline JSON analysis")
	usage := errors.New("invalid field arguments, see questlock semantic field --help")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			f.SetOutput(diag)
			f.Usage()
			return nil
		}
		return usage
	}
	choices := 0
	for _, on := range []bool{*example, *preflight, *queue, *template, *disputes, *feedback != ""} {
		if on {
			choices++
		}
	}
	if choices != 1 || f.NArg() != 0 || *example != (*input == "") || *tie != "" && *feedback == "" {
		return usage
	}
	reviews := *disputes || *feedback != ""
	if reviews != (*first != "") || reviews != (*second != "") {
		return usage
	}
	if *example {
		return semantic.WriteFieldExample(out)
	}
	var files []*os.File
	defer func() {
		for _, file := range files {
			file.Close()
		}
	}()
	var inputs [5]io.Reader
	for i, path := range []string{*input, *first, *second, *tie, *feedback} {
		if path == "" {
			continue
		}
		file, err := os.Open(path)
		if err != nil {
			return errors.New("cannot open field input")
		}
		files = append(files, file)
		inputs[i] = file
	}
	study, err := semantic.ReadFieldStudy(inputs[0])
	if err != nil {
		return err
	}
	switch {
	case *preflight:
		return writeModelJSON(out, study.Preflight())
	case *queue:
		return study.WriteReviewQueue(out)
	case *template:
		return study.WriteFeedbackTemplate(out)
	case *disputes:
		return study.WriteDisputes(out, inputs[1], inputs[2])
	}
	report, err := study.Evaluate(inputs[1], inputs[2], inputs[3], inputs[4])
	if err != nil {
		return err
	}
	return writeModelJSON(out, report)
}
