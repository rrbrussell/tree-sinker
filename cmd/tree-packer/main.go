package main

import (
	_ "fmt"
	"log"
	"os"

	arg "github.com/alexflint/go-arg"
)

type args struct {
	RepositoryName string `arg:"positional,required" help:"The repository that was syncronized."`
	SyncURI        string `arg:"positional,required" help:"The upstream URI the repository was syncronized from."`
	RepositoryPath string `arg:"positional,required" help:"The local path of the repository."`
}

func (args) Version() string {
	return "tree-packer version 0.5.0"
}

func (args) Description() string {
	return "tree-packer packages a portage tree into a squashfs and some " +
		"metadata for later consumption by tree-sinker. See /usr/share/doc/" +
		"tree-sinker/example-tree-packer.ini for an example configuration file."
}

func (args) Epilogue() string {
	return "For more information about using tree-packer please see the " +
		"manpage, README.md in /usr/share/doc/tree-sinker, or the github at " +
		"https://github.com/rrbrussell/tree-sinker/."
}

func main() {
	var args args
	config := arg.Config{Program: "tree-packer"}
	p, err := arg.NewParser(config, &args)
	if err != nil {
		log.Fatalf("Error in the arguments structure: %v\n", err)
	}
	p.MustParse(os.Args[1:])
	log.Println("command line arguments parsed.")
}
