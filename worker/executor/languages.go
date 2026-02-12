package executor

type LanguageConfig struct {
	Image        string
	CompileCmd   []string
	RunCmd       []string
	SourceFile   string
	NeedsCompile bool
}

var Languages = map[string]LanguageConfig{
	// Compiled Languages
	"cpp": {
		Image:        "gcc:12",
		CompileCmd:   []string{"g++", "-std=c++17", "-O2", "-Wall", "-o", "/tmp/program", "/code/source.cpp"},
		RunCmd:       []string{"/tmp/program"},
		SourceFile:   "source.cpp",
		NeedsCompile: true,
	},
	"c": {
		Image:        "gcc:12",
		CompileCmd:   []string{"gcc", "-std=c17", "-O2", "-Wall", "-o", "/tmp/program", "/code/source.c"},
		RunCmd:       []string{"/tmp/program"},
		SourceFile:   "source.c",
		NeedsCompile: true,
	},
	"java": {
		Image:        "eclipse-temurin:17-jdk-alpine",
		CompileCmd:   []string{"javac", "/code/Main.java"},
		RunCmd:       []string{"java", "-cp", "/code", "Main"},
		SourceFile:   "Main.java",
		NeedsCompile: true,
	},
	"rust": {
		Image:        "rust:1.75-alpine",
		CompileCmd:   []string{"rustc", "-O", "/code/source.rs", "-o", "/tmp/program"},
		RunCmd:       []string{"/tmp/program"},
		SourceFile:   "source.rs",
		NeedsCompile: true,
	},
	"go": {
		Image:        "golang:1.21-alpine",
		CompileCmd:   []string{"sh", "-c", "GOCACHE=/tmp GOPATH=/tmp GO111MODULE=off GOMAXPROCS=1 go build -gcflags=all=-trimpath=/ -asmflags=all=-trimpath=/ -o /tmp/program /code/source.go"},
		RunCmd:       []string{"/tmp/program"},
		SourceFile:   "source.go",
		NeedsCompile: true,
	},


	// Interpreted Languages
	"python": {
		Image:        "python:3.11-alpine",
		CompileCmd:   nil,
		RunCmd:       []string{"python3", "/code/source.py"},
		SourceFile:   "source.py",
		NeedsCompile: false,
	},
	"python2": {
		Image:        "python:2.7-slim",
		CompileCmd:   nil,
		RunCmd:       []string{"python2", "/code/source.py"},
		SourceFile:   "source.py",
		NeedsCompile: false,
	},
	"javascript": {
		Image:        "node:20-alpine",
		CompileCmd:   nil,
		RunCmd:       []string{"node", "/code/source.js"},
		SourceFile:   "source.js",
		NeedsCompile: false,
	},
	"typescript": {
		Image:        "node:20-alpine",
		CompileCmd:   []string{"sh", "-c", "npm install -g typescript > /dev/null 2>&1 && tsc /code/source.ts --outDir /tmp"},
		RunCmd:       []string{"node", "/tmp/source.js"},
		SourceFile:   "source.ts",
		NeedsCompile: true,
	},
	"ruby": {
		Image:        "ruby:3.2-alpine",
		CompileCmd:   nil,
		RunCmd:       []string{"ruby", "/code/source.rb"},
		SourceFile:   "source.rb",
		NeedsCompile: false,
	},
	"php": {
		Image:        "php:8.2-cli-alpine",
		CompileCmd:   nil,
		RunCmd:       []string{"php", "/code/source.php"},
		SourceFile:   "source.php",
		NeedsCompile: false,
	},
	"perl": {
		Image:        "perl:5.38-slim",
		CompileCmd:   nil,
		RunCmd:       []string{"perl", "/code/source.pl"},
		SourceFile:   "source.pl",
		NeedsCompile: false,
	},
	"bash": {
		Image:        "bash:5.2-alpine3.19",
		CompileCmd:   nil,
		RunCmd:       []string{"bash", "/code/source.sh"},
		SourceFile:   "source.sh",
		NeedsCompile: false,
	},
	"r": {
		Image:        "r-base:4.3.2",
		CompileCmd:   nil,
		RunCmd:       []string{"Rscript", "/code/source.r"},
		SourceFile:   "source.r",
		NeedsCompile: false,
	},
	"swift": {
		Image:        "swift:5.9-jammy",
		CompileCmd:   []string{"swiftc", "/code/source.swift", "-o", "/tmp/program"},
		RunCmd:       []string{"/tmp/program"},
		SourceFile:   "source.swift",
		NeedsCompile: true,
	},
	"kotlin": {
		Image:        "zenika/kotlin:1.9-jdk17-slim",
		CompileCmd:   []string{"kotlinc", "/code/source.kt", "-include-runtime", "-d", "/tmp/program.jar"},
		RunCmd:       []string{"java", "-jar", "/tmp/program.jar"},
		SourceFile:   "source.kt",
		NeedsCompile: true,
	},
	"csharp": {
		Image:        "mcr.microsoft.com/dotnet/sdk:8.0-alpine",
		CompileCmd:   []string{"csc", "/out:/tmp/program.exe", "/code/source.cs"},
		RunCmd:       []string{"dotnet", "/tmp/program.exe"},
		SourceFile:   "source.cs",
		NeedsCompile: true,
	},
}
