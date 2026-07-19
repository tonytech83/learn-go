package dsl

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/repo"
	"github.com/bazelbuild/bazel-gazelle/resolve"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type DslLanguage struct{}

// We should implement language.Language
func NewLanguage() language.Language { return &DslLanguage{} }

func (*DslLanguage) Name() string { return "dsl" }

// 1. Gazelle reads all files
// 2. We takes only the files with extension .dsl
// 3. Parse each file with ParseDSL
// 4. Return the generated rules
func (*DslLanguage) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	var gen []*rule.Rule

	for _, f := range args.RegularFiles {
		fileExtension := filepath.Ext(f)

		// we are aming only dsl files
		// strings.EqualFold does case-insensitive comparison
		if !strings.EqualFold(fileExtension, ".dsl") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(args.Dir, f)) // args.Dir comes from Gazelle
		if err != nil {
			log.Printf("dsl: reading %s: %v", filepath.Join(args.Dir, f), err)
			continue // here we should provide error
		}

		// call ParseDSL for each .dsl file find by Gazelle and the func returns multiple rules ([]*rule.Rule)
		gen = append(gen, ParseDSL(string(data))...)
	}

	imports := make([]interface{}, len(gen))
	return language.GenerateResult{
		Gen:     gen,
		Imports: imports,
	}
}

// Here we defines the types of rules
func (*DslLanguage) Kinds() map[string]rule.KindInfo {
	return map[string]rule.KindInfo{
		"cc_library": {},
		"cc_binary":  {},
	}
}

// Loads the Kinds
func (*DslLanguage) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{
		{
			Name:    "@rules_cc//cc:defs.bzl",
			Symbols: []string{"cc_library", "cc_binary"},
		},
	}
}

func (*DslLanguage) Fix(c *config.Config, f *rule.File) {}

func (*DslLanguage) RegisterFlags(fs *flag.FlagSet, cmd string, c *config.Config) {}

func (*DslLanguage) CheckFlags(fs *flag.FlagSet, c *config.Config) error { return nil }

func (*DslLanguage) KnownDirectives() []string { return []string{} }

func (*DslLanguage) Configure(c *config.Config, rel string, f *rule.File) {}

func (*DslLanguage) Imports(c *config.Config, r *rule.Rule, f *rule.File) []resolve.ImportSpec {
	return []resolve.ImportSpec{}
}

func (*DslLanguage) Embeds(r *rule.Rule, from label.Label) []label.Label { return []label.Label{} }

func (*DslLanguage) Resolve(c *config.Config, ix *resolve.RuleIndex, rc *repo.RemoteCache, r *rule.Rule, imports interface{}, from label.Label) {
}
