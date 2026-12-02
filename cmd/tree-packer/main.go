package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	arg "github.com/alexflint/go-arg"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/rrbrussell/tree-sinker/internal/library"
	"golang.org/x/crypto/blake2b"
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
	Htdocs      string `toml:"htdocs" comment:"The path to the webserver's htdocs directory. This directory must be writable by the portage user and readable by the webserver."`
	Compression string `toml:"compression" comment:"The compression method to use for the squashfs. Valid values are: gzip, xz, and zstd. The default is xz."`
}

func main() {
	main_start_time := time.Now()
	var args args
	var cfg config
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
	metadata := library.NewEntryMetadata(args.RepositoryName)
	log.Println("Finding egencache...")
	egencachePath, err := exec.LookPath("egencache")
	if err != nil {
		log.Printf("Error finding egencache: %v\n", err)
		log.Fatalf("The path searched was: %v\n", os.Getenv("PATH"))
	}
	log.Println("Found egencache at:", egencachePath)
	log.Println("Regenerating the metadata cache for the", args.RepositoryName,
		"repository...")
	log.Println("This may take a while.")
	jobs_string := fmt.Sprintf("--jobs=%d", runtime.GOMAXPROCS(0))
	runtime.SetDefaultGOMAXPROCS()
	egencacheCmd := exec.Command(egencachePath, "--update",
		"--update-manifests", "--sign-manifests", "n", "--strict-manifests",
		"y", jobs_string, "--repo="+args.RepositoryName)
	startTime := time.Now()
	_ = egencacheCmd
	/* err = egencacheCmd.Run()
	if err != nil {
		log.Fatalf("Error running egencache: %v\n", err)
	} */
	endTime := time.Now()
	elapsedTime := endTime.Sub(startTime)
	log.Printf("Metadata cache regenerated in %v.", elapsedTime)
	// Create a temporary directory.
	tempdir, err := os.MkdirTemp("", "tree-packer-")
	if err != nil {
		log.Fatalf("Error creating temporary directory: %v\n", err)
	}
	// defer os.RemoveAll(tempdir)
	err = os.Chdir(tempdir)
	if err != nil {
		log.Fatalf("Error changing to temporary directory: %v\n", err)
	}
	// Temporary directory created and is now the working directory.
	// Create the squashfs file.
	mksquashfsPath, err := exec.LookPath("mksquashfs")
	if err != nil {
		log.Printf("Error finding mksquashfs: %v\n", err)
		log.Fatalf("The path searched was: %v\n", os.Getenv("PATH"))
	}
	log.Println("Found mksquashfs at:", mksquashfsPath)
	squashfsFileName := filepath.Join(tempdir, metadata.SquashfsFileName())
	log.Println("Creating the squashfs file", squashfsFileName, "...")
	mksquashfsCmd := exec.Command(mksquashfsPath,
		args.RepositoryPath, squashfsFileName,
		"-e", ".git",
		"-comp", cfg.Compression,
		"-repro-time", fmt.Sprintf("%d", metadata.Timestamp.Unix()),
		"-all-root",
		"-force-file-mode", "0644",
		"-force-dir-mode", "0755",
		"-no-exports", "-no-xattrs", "-noappend")
	log.Printf("Running mksquashfs with the following command: %v\n", mksquashfsCmd.Args)
	startTime = time.Now()
	err = mksquashfsCmd.Run()
	if err != nil {
		log.Fatalf("Error running mksquashfs: %v\n", err)
	}
	endTime = time.Now()
	elapsedTime = endTime.Sub(startTime)
	log.Printf("Squashfs file created in %v.\n", elapsedTime)
	// The squashfs file has been created. Now create the checksum files.
	log.Println("Creating the checksum files...")
	squashfsFile, err := os.Open(squashfsFileName)
	if err != nil {
		log.Fatalf("Error opening the squashfs file: %v\n", err)
	}
	defer squashfsFile.Close()
	squashfsFileInfo, err := squashfsFile.Stat()
	if err != nil {
		log.Fatalf("Error getting the squashfs file size: %v\n", err)
	}
	metadata.Size = squashfsFileInfo.Size()
	blake2bHasher, err := blake2b.New256(nil)
	if err != nil {
		log.Fatalf("Error creating Blake2b hasher: %v\n", err)
	}
	writenbytes, err := squashfsFile.WriteTo(blake2bHasher)
	if err != nil || writenbytes != squashfsFileInfo.Size() {
		log.Fatalf("Error hashing the squashfs file: %v\n", err)
	}
	metadata.SetHash(blake2bHasher.Sum(nil))
	checksumFileName := filepath.Join(tempdir, metadata.HashFileName())
	checksumFile, err := os.OpenFile(checksumFileName,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC|os.O_EXCL, 0644)
	if err != nil {
		log.Fatalf("Error creating the checksum file: %v\n", err)
	}
	defer checksumFile.Close()
	//"BLAKE2B (filename) = checksum" format is used for the contents of the
	// checksum file.
	// This is the BSD format for checksums.
	// The GNU format is "checksum filename".
	fmt.Fprint(checksumFile, metadata.HashFileContents())
	log.Println("Checksum file created:", checksumFileName)
	// New in version 0.5.0: Update or create the metadata file for this
	// repository.

	log.Printf("Total execustion time: %v\n", time.Since(main_start_time))
}

// The big pile of message strings that are used in the program.
