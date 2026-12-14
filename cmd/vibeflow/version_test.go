package main

import "testing"

func TestVersionFromBuildInfo(t *testing.T) {
	cases := []struct {
		name         string
		ldflags      string
		buildVersion string
		want         string
	}{
		{"ldflags 优先", "v9.9.9", "v0.0.1", "v9.9.9"},
		{"构建信息回退", "dev", "v0.0.1", "v0.0.1"},
		{"空构建信息退回 dev", "", "(devel)", "dev"},
		{"两者皆空", "", "", "dev"},
		{"只给构建信息", "", "v0.0.2", "v0.0.2"},
	}
	for _, c := range cases {
		if got := resolveVersion(c.ldflags, c.buildVersion); got != c.want {
			t.Errorf("%s：期望 %q，实际 %q", c.name, c.want, got)
		}
	}
}
