package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Opt-in real SDK integration. No model calls or production mocks.
func TestGardenDotnetConsumer(t *testing.T) {
	analyzer := os.Getenv("PSTACK_DOTNET_ANALYZER")
	if analyzer == "" {
		t.Skip("set PSTACK_DOTNET_ANALYZER to the trusted built Engineering.Analyzers.dll")
	}
	if !filepath.IsAbs(analyzer) {
		t.Fatal("analyzer path must be absolute")
	}
	info, err := os.Stat(analyzer)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("analyzer unavailable: %v", err)
	}
	dotnet, err := exec.LookPath("dotnet")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "global.json"), `{"sdk":{"version":"10.0.100","rollForward":"latestFeature","allowPrerelease":false}}`)
	writeFixture(t, filepath.Join(root, ".globalconfig"), "is_global = true\nengineering_architecture_prefix = Merchant\n")
	writeFixture(t, filepath.Join(root, "Directory.Build.props"), `<Project>
  <PropertyGroup>
    <TargetFramework>net10.0</TargetFramework>
    <EnableNETAnalyzers>false</EnableNETAnalyzers>
    <RunAnalyzersDuringBuild>true</RunAnalyzersDuringBuild>
  </PropertyGroup>
  <ItemGroup>
    <Analyzer Include="$(EngineeringAnalyzer)" />
    <GlobalAnalyzerConfigFiles Include="$(MSBuildThisFileDirectory).globalconfig" />
  </ItemGroup>
</Project>`)
	for _, layer := range []string{"Domain", "Infrastructure", "Api", "Worker"} {
		dir := filepath.Join(root, layer)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		var refs string
		switch layer {
		case "Domain":
			refs = `<ProjectReference Include="../Infrastructure/Merchant.Infrastructure.csproj" Condition="'$(SeedDefect)' == 'true'" />`
		case "Infrastructure":
			refs = `<ProjectReference Include="../Domain/Merchant.Domain.csproj" Condition="'$(SeedDefect)' != 'true'" />`
		case "Api", "Worker":
			refs = `<ProjectReference Include="../Domain/Merchant.Domain.csproj" /><ProjectReference Include="../Infrastructure/Merchant.Infrastructure.csproj" />`
		}
		writeFixture(t, filepath.Join(dir, "Merchant."+layer+".csproj"), "<Project Sdk=\"Microsoft.NET.Sdk\"><ItemGroup>"+refs+"</ItemGroup></Project>")
		writeFixture(t, filepath.Join(dir, "Marker.cs"), "namespace Merchant."+layer+"; public sealed class Marker {}")
	}
	build := func(layer, defect string) (string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, dotnet, "build", filepath.Join(root, layer, "Merchant."+layer+".csproj"), "--nologo", "--verbosity", "minimal", "--no-incremental", "-p:EngineeringAnalyzer="+analyzer, "-p:SeedDefect="+defect)
		cmd.Dir = root
		cmd.WaitDelay = 2 * time.Second
		var output discoveryBuffer
		cmd.Stdout, cmd.Stderr = &output, &output
		err := cmd.Run()
		if ctx.Err() != nil || output.truncated {
			t.Fatalf("inconclusive build: %v, truncated=%v", ctx.Err(), output.truncated)
		}
		return string(output.data), err
	}
	for _, layer := range []string{"Domain", "Infrastructure", "Api", "Worker"} {
		if output, err := build(layer, "false"); err != nil {
			t.Fatalf("clean %s failed: %v\n%s", layer, err, output)
		}
	}
	output, err := build("Domain", "true")
	if err == nil || !strings.Contains(output, "error ENG0010:") {
		t.Fatalf("seeded defect must fail specifically with ENG0010: %v\n%s", err, output)
	}
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "error ") && !strings.Contains(line, "error ENG0010:") {
			t.Fatalf("unrelated build failure: %s", line)
		}
	}
	if output, err := build("Domain", "false"); err != nil {
		t.Fatalf("corrected fixture failed: %v\n%s", err, output)
	}
}
