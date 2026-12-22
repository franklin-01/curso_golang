package main

import (
	"runtime/debug"
	"testing"
)

func TestDescrever(t *testing.T) {
	for _, c := range []struct {
		versao, revisao, alterada, certo string
	}{
		{"1.2.0", "a1b2c3d4e5f6a7b8", "false", "loja 1.2.0 (a1b2c3d4e5f6) go9.9 linux/arm64"},
		{"1.2.0", "a1b2c3d4e5f6a7b8", "true", "loja 1.2.0 (a1b2c3d4e5f6, alterada) go9.9 linux/arm64"},
		{"x", "abc", "", "loja x (abc) go9.9 linux/arm64"},
		{"desenvolvimento", "", "", "loja desenvolvimento go9.9 linux/arm64"},
	} {
		info := &debug.BuildInfo{GoVersion: "go9.9", Settings: []debug.BuildSetting{{Key: "GOARCH", Value: "arm64"}, {Key: "GOOS", Value: "linux"}}}
		if c.revisao != "" {
			info.Settings = append(info.Settings, debug.BuildSetting{Key: "vcs.revision", Value: c.revisao}, debug.BuildSetting{Key: "vcs.modified", Value: c.alterada})
		}
		if s := descrever(c.versao, info); s != c.certo {
			t.Errorf("descrever deu %q; o certo e %q", s, c.certo)
		}
	}
}
