package main

import "runtime"

type Version struct {
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	Commit    string `json:"commit"`
}

func GetVersion() Version {
	return Version{
		Version: "1.0.0",
		GoVersion: runtime.Version(),
		Commit: "latest",
	}
}
