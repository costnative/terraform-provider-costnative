package provider_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// The registry shows import.sh on the resource's page, so every command in it must name an instance of
// that resource and an ID the resource takes.
func TestImportExamplesUseIDsTheirResourceTakes(t *testing.T) {
	files, err := filepath.Glob("../../examples/resources/*/import.sh")
	if err != nil || len(files) == 0 {
		t.Fatalf("found import examples %v, %v; want some", files, err)
	}
	for _, file := range files {
		typeName := filepath.Base(filepath.Dir(file))
		t.Run(typeName, func(t *testing.T) {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			declared, err := os.ReadFile(filepath.Join(filepath.Dir(file), "resource.tf"))
			if err != nil {
				t.Fatal(err)
			}
			commands := 0
			for lines := bufio.NewScanner(bytes.NewReader(text)); lines.Scan(); {
				if !strings.HasPrefix(lines.Text(), "terraform import ") {
					continue
				}
				commands++
				fields := strings.Fields(lines.Text())
				if len(fields) != 4 || !strings.HasPrefix(fields[2], typeName+".") {
					t.Errorf("%q does not import one %s", lines.Text(), typeName)
					continue
				}
				block := fmt.Sprintf("resource %q %q {", typeName, strings.TrimPrefix(fields[2], typeName+"."))
				if !bytes.Contains(declared, []byte(block)) {
					t.Errorf("%q imports an instance that resource.tf, shown above it, does not declare", lines.Text())
				}
				server, err := factories["costnative"]()
				if err != nil {
					t.Fatal(err)
				}
				resp, err := server.ImportResourceState(context.Background(),
					&tfprotov6.ImportResourceStateRequest{TypeName: typeName, ID: fields[3]})
				if err != nil {
					t.Fatal(err)
				}
				for _, d := range resp.Diagnostics {
					t.Errorf("%s: %s: %s", fields[3], d.Summary, d.Detail)
				}
			}
			if commands == 0 {
				t.Error("import.sh imports nothing")
			}
		})
	}
}
