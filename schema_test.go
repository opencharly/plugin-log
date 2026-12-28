package log

import (
	"os"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/opencharly/spec/schemacompose"
	"github.com/opencharly/spec/schemaparams"
)

// TestLogSubcommandIsACommandRow validates the schema the way core reads it: the plugin module
// composed with the spec schema, #LogSubcommand unified with spec's #CommandRow (D-SCH-10, D-CLI-8).
func TestLogSubcommandIsACommandRow(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	forms, err := schemacompose.ServedText(ctx, "import \"github.com/opencharly/spec/schema\"\n\nrow: schema.#CommandRow\n")
	if err != nil {
		t.Fatal(err)
	}
	def := schema.LookupPath(cue.ParsePath("#LogSubcommand"))
	if !def.Exists() {
		t.Fatal("the module does not define #LogSubcommand")
	}
	if err := def.Unify(forms.LookupPath(cue.ParsePath("row"))).Validate(); err != nil {
		t.Fatalf("#LogSubcommand is no #CommandRow: %v", err)
	}
	mutates, err := def.LookupPath(cue.ParsePath("mutates")).Bool()
	if err != nil || mutates {
		t.Errorf("log only reads, so it takes no lock (D-DEP-4): %v %v", mutates, err)
	}
	if len(def.Doc()) == 0 {
		t.Error("#LogSubcommand has no doc comment")
	}
}

// TestParamsAreGeneratedFromTheSchema fails when params/ is not what the schema generates (D-LAW-4).
func TestParamsAreGeneratedFromTheSchema(t *testing.T) {
	want, err := schemaparams.Generate("schema", "params")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("params/cue_types_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("params/cue_types_gen.go differs from the schema: run `charly candy params plugin-log`")
	}
}

// TestManifestServesTheWord pins what the manifest says the module serves (D-PLUG-12).
func TestManifestServesTheWord(t *testing.T) {
	manifest, err := os.ReadFile("charly.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"module: github.com/opencharly/plugin-log\n", "subcommand: {log: {}}"} {
		if !strings.Contains(string(manifest), want) {
			t.Errorf("charly.yml lacks %q", want)
		}
	}
}
