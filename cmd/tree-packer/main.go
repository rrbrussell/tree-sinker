package main

import (
	"fmt"
	_ "fmt"
	"log"
	"os"
	"os/exec"
	_ "path/filepath"
	"runtime"
	"time"

	arg "github.com/alexflint/go-arg"
	toml "github.com/pelletier/go-toml/v2"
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

type config struct {
	Htdocs      string   `toml:"htdocs" comment:"The path to the webserver's htdocs directory. This directory must be writable by the portage user and readable by the webserver."`
	Compression string   `toml:"compression" comment:"The compression method to use for the squashfs. Valid values are: gzip, xz, and zstd. The default is xz."`
	Checksum    []string `toml:"checksum" comment:"The checksum methods to use for the squashfs. Valid values are: blake2b, blake3. The default is only blake3. Add blake2b if you are serving clients before version 0.5.0"`
}

func main() {
	var args args
	var cfg config
	cfg.Checksum = []string{"blake3"}
	cfg.Compression = "xz"
	cfg.Htdocs = "/var/www/localhost/htdocs/portage_trees"
	b, err := toml.Marshal(&cfg)
	if err != nil {
		log.Fatalf("Error marshalling the config: %v\n", err)
	}
	log.Println("Default configuration file contents:")
	log.Println(string(b))

	argpconfig := arg.Config{Program: "tree-packer"}
	p, err := arg.NewParser(argpconfig, &args)
	if err != nil {
		log.Fatalf("Error in the arguments structure: %v\n", err)
	}
	p.MustParse(os.Args[1:])
	log.Println("Command line arguments parsed.")
	log.Println("Finding egencache...")
	egencachePath, err := exec.LookPath("egencache")
	if err != nil {
		log.Printf("Error finding egencache: %v\n", err)
		log.Fatal(EGENCACHE_NOT_FOUND_MESSAGE)
	}
	log.Println("Found egencache at:", egencachePath)
	log.Println("Regenerating the metadata cache for the", args.RepositoryName,
		"repository...")
	log.Println("This may take a while.")
	startTime := time.Now()
	jobs_string := fmt.Sprintf("--jobs=%d", runtime.GOMAXPROCS(0))
	egencacheCmd := exec.Command(egencachePath, "--update",
		"--update-manifests", "--sign-manifests", "n", "--strict-manifests",
		"y", jobs_string, "--repo="+args.RepositoryName)
	err = egencacheCmd.Run()
	if err != nil {
		log.Fatalf("Error running egencache: %v\n", err)
	}
	endTime := time.Now()
	elapsedTime := endTime.Sub(startTime)
	log.Printf("Metadata cache regenerated in %v.", elapsedTime)

}

// The big pile of message strings that are used in the program.

const EGENCACHE_NOT_FOUND_MESSAGE string = "egencache is required for " +
	"tree-packer to work. If you are not on a Gentoo system, you can also " +
	"install egencache from source by following the instructions at " +
	"https://wiki.gentoo.org/wiki/Egencache"
