package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExportDotenv(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
		output []string
	}{
		{
			name:   "simple string, simple test",
			params: map[string]string{"foo": "bar"},
			output: []string{`FOO="bar"`},
		},
		{
			name:   "literal dollar signs should be properly escaped",
			params: map[string]string{"foo": "bar", "baz": `$qux`},
			output: []string{`FOO="bar"`, `BAZ="\$qux"`},
		},
		{
			name:   "double quotes should be fully escaped",
			params: map[string]string{"foo": "bar", "baz": `"qux"`},
			output: []string{`FOO="bar"`, `BAZ="\"qux\""`},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := exportAsEnvFile(test.params, buf)

			assert.Nil(t, err)
			assert.ElementsMatch(t, test.output, strings.Split(strings.TrimSpace(buf.String()), "\n"))
		})
	}
}

func TestExportTFvars(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		output string
	}{
		{"simple string", `bar`, `foo = "bar"`},
		{"dollar signs and backticks are literal", "pa$$w`rd", "foo = \"pa$$w`rd\""},
		{"template sequences are escaped", `${a} %{b}`, `foo = "$${a} %%{b}"`},
		{"quotes, backslashes and newlines are escaped", "\"a\\b\"\r\n", `foo = "\"a\\b\"\r\n"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := exportAsTFvars(map[string]string{"tf_var_foo": test.value}, buf)

			assert.Nil(t, err)
			assert.Equal(t, test.output+"\n", buf.String())
		})
	}
}
