package aom

import (
	"path/filepath"

	"github.com/mgenware/ku-builder"
)

var repo = &ku.RepoInfo{
	Url:  "https://aomedia.googlesource.com/aom",
	Name: "libaom",
	Tag:  "v3.15.3",
}

func BuildLibaom(be *ku.BuildEnv) {
	p := ku.NewCMakeProject(repo, be, ku.LibTypeStatic)

	args := []string{}
	if be.OSEnv.IsAndroidPlatform() {
		repoSrcPath := p.CoreBuilder().CloneAndGotoRepoSource()
		androidConfigPath := filepath.Join(repoSrcPath, "cmake", "toolchains", "android.cmake")

		args = append(args,
			"-DAOM_ANDROID_NDK_PATH="+be.OSEnv.GetNDKPath(),
			"-DCMAKE_TOOLCHAIN_FILE="+androidConfigPath,
		)
	}
	args = append(args,
		"-DCONFIG_PIC=1",
		"-DENABLE_TESTS=0",
		"-DENABLE_DOCS=0",
		"-DENABLE_EXAMPLES=0",
		"-DENABLE_TESTDATA=0",
		"-DENABLE_TOOLS=0",
	)

	// For iOS simulator, we need to specify the architecture.
	if be.SDK == ku.SDKIosSimulator && be.Arch == ku.ArchArm64 {
		args = append(args, "-DCMAKE_OSX_ARCHITECTURES="+string(be.Arch))
	}

	p.Init(&ku.ProjectInitOptions{
		GetCmakeSetupArgsOptions: &ku.GetCmakeGenArgsOptions{
			// TODO: disable this?
			EnableSystemPath: true,
		},
		Args: args,
	})
	p.Build()
	p.Install("libaom", nil)
}
