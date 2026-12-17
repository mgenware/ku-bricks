package de265

import (
	"github.com/mgenware/ku-builder"
)

var repo = &ku.RepoInfo{
	Url:  "https://github.com/strukturag/libde265",
	Name: "libde265",
	Tag:  "v1.1.3",
}

func BuildLibde265(be *ku.BuildEnv) {
	p := ku.NewCMakeProject(repo, be, ku.LibTypeStatic)
	p.Init(&ku.ProjectInitOptions{
		Args: []string{
			"-DENABLE_SDL=OFF",
			"-DBUILD_SHARED_LIBS=OFF",
		},
	})
	p.Build()
	p.Install("libde265", nil)
}
