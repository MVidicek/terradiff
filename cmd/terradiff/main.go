// Package main is the entry point for the terradiff CLI.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MVidicek/terradiff/internal/diff"
	"github.com/MVidicek/terradiff/internal/output"
	"github.com/MVidicek/terradiff/internal/reader"
	"github.com/MVidicek/terradiff/internal/server"
)

// Version is set at build time via ldflags.
var Version = "dev"

func main() {
	root := &cobra.Command{
		Use:   "terradiff",
		Short: "git diff for geospatial data",
		Long:  "Compare GeoJSON, GeoPackage, and Shapefiles. See what changed between two versions of a dataset.",
	}

	root.AddCommand(diffCmd())
	root.AddCommand(serveCmd())
	root.AddCommand(versionCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func diffCmd() *cobra.Command {
	var (
		formatFlag   string
		matchBy      string
		matchField   string
		threshold    float64
		outputFile   string
		noColor      bool
	)

	cmd := &cobra.Command{
		Use:   "diff <file-a> <file-b>",
		Short: "Compare two geospatial files",
		Long:  "Read two geospatial files, match features, and report differences in geometry and attributes.",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			pathA, pathB := args[0], args[1]

			readerA, err := reader.ForPath(pathA)
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", pathA, err)
			}
			readerB, err := reader.ForPath(pathB)
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", pathB, err)
			}

			featuresA, err := readerA.ReadFeatures(pathA)
			if err != nil {
				return fmt.Errorf("reading %s: %w", pathA, err)
			}
			featuresB, err := readerB.ReadFeatures(pathB)
			if err != nil {
				return fmt.Errorf("reading %s: %w", pathB, err)
			}

			strategy, err := matchingStrategy(matchBy, matchField, threshold)
			if err != nil {
				return err
			}

			engine := diff.NewEngine(strategy)
			result := engine.Compare(featuresA, featuresB)

			formatter, err := outputFormatter(formatFlag, outputFile, noColor)
			if err != nil {
				return err
			}

			var w *os.File
			if outputFile != "" {
				w, err = os.Create(outputFile)
				if err != nil {
					return fmt.Errorf("creating output file: %w", err)
				}
				defer w.Close()
			} else {
				w = os.Stdout
			}

			return formatter.Write(result, w)
		},
	}

	cmd.Flags().StringVarP(&formatFlag, "format", "f", "table", "output format: table, json, html")
	cmd.Flags().StringVarP(&matchBy, "match-by", "m", "hybrid", "matching strategy: id, spatial, hybrid")
	cmd.Flags().StringVar(&matchField, "match-field", "id", "property field for ID-based matching")
	cmd.Flags().Float64VarP(&threshold, "threshold", "t", 100.0, "max distance in meters for spatial matching")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "write output to file instead of stdout")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored output")

	return cmd
}

func serveCmd() *cobra.Command {
	var (
		port       int
		fileA      string
		fileB      string
		matchBy    string
		matchField string
		threshold  float64
		open       bool
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Launch the web viewer for visual diff inspection",
		RunE: func(cmd *cobra.Command, args []string) error {
			if fileA == "" || fileB == "" {
				return fmt.Errorf("both --file-a and --file-b are required")
			}

			readerA, err := reader.ForPath(fileA)
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", fileA, err)
			}
			readerB, err := reader.ForPath(fileB)
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", fileB, err)
			}

			featuresA, err := readerA.ReadFeatures(fileA)
			if err != nil {
				return fmt.Errorf("reading %s: %w", fileA, err)
			}
			featuresB, err := readerB.ReadFeatures(fileB)
			if err != nil {
				return fmt.Errorf("reading %s: %w", fileB, err)
			}

			strategy, err := matchingStrategy(matchBy, matchField, threshold)
			if err != nil {
				return err
			}

			engine := diff.NewEngine(strategy)
			result := engine.Compare(featuresA, featuresB)

			srv := server.New(port, result, open)
			fmt.Fprintf(os.Stderr, "terradiff web viewer running at http://localhost:%d\n", port)
			return srv.ListenAndServe()
		},
	}

	cmd.Flags().IntVarP(&port, "port", "p", 8080, "port to listen on")
	cmd.Flags().StringVar(&fileA, "file-a", "", "first geospatial file")
	cmd.Flags().StringVar(&fileB, "file-b", "", "second geospatial file")
	cmd.Flags().StringVarP(&matchBy, "match-by", "m", "hybrid", "matching strategy: id, spatial, hybrid")
	cmd.Flags().StringVar(&matchField, "match-field", "id", "property field for ID-based matching")
	cmd.Flags().Float64VarP(&threshold, "threshold", "t", 100.0, "max distance in meters for spatial matching")
	cmd.Flags().BoolVar(&open, "open", false, "open browser automatically")

	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("terradiff %s\n", Version)
		},
	}
}

func matchingStrategy(matchBy, matchField string, threshold float64) (diff.Matcher, error) {
	switch matchBy {
	case "id":
		return diff.NewIDMatcher(matchField), nil
	case "spatial":
		return diff.NewSpatialMatcher(threshold), nil
	case "hybrid":
		return diff.NewHybridMatcher(matchField, threshold), nil
	default:
		return nil, fmt.Errorf("unknown matching strategy: %s (expected id, spatial, or hybrid)", matchBy)
	}
}

func outputFormatter(format, outputFile string, noColor bool) (output.Formatter, error) {
	switch format {
	case "table":
		return output.NewTerminalFormatter(noColor), nil
	case "json":
		return output.NewJSONFormatter(), nil
	case "html":
		return output.NewHTMLFormatter(), nil
	default:
		return nil, fmt.Errorf("unknown output format: %s (expected table, json, or html)", format)
	}
}
