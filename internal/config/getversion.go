package config

import "runtime/debug"

var Versao = ""

func PegarVersao() string {
	var gitcommit string = ""

	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				gitcommit = setting.Value[:7]

			}
		}
	}
	return "v" + Versao + " (" + gitcommit + ")"
}
