package cmd

import "testing"

func TestRemapExportPath(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "preserves module angle markdown path",
			in:   ".modernpath/my-app/architecture/configuration/modules/core-config/code_structure/code-structure-core-config-configuration.md",
			want: ".modernpath/my-app/architecture/configuration/modules/core-config/code_structure/code-structure-core-config-configuration.md",
		},
		{
			name: "preserves module overview-angle markdown path",
			in:   ".modernpath/my-app/architecture/configuration/modules/core-config/overview/overview-core-config-configuration.md",
			want: ".modernpath/my-app/architecture/configuration/modules/core-config/overview/overview-core-config-configuration.md",
		},
		{
			name: "keeps module overview in place",
			in:   ".modernpath/my-app/architecture/configuration/modules/core-config/overview.md",
			want: ".modernpath/my-app/architecture/configuration/modules/core-config/overview.md",
		},
		{
			name: "keeps non-module paths unchanged",
			in:   ".modernpath/my-app/architecture/configuration/code_structure/code-structure-application-configuration.md",
			want: ".modernpath/my-app/architecture/configuration/code_structure/code-structure-application-configuration.md",
		},
		{
			name: "keeps deeper nested paths unchanged",
			in:   ".modernpath/my-app/architecture/configuration/modules/core-config/code_structure/extra/nested.md",
			want: ".modernpath/my-app/architecture/configuration/modules/core-config/code_structure/extra/nested.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := remapExportPath(tt.in)
			if got != tt.want {
				t.Fatalf("remapExportPath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
