# Tree-Sinker

This is a small set of programs that I am using to manage compressed readonly
copies of the Gentoo Portage tree and the various overlays that I use. I am
opening this program up under the terms of the GPL-2.0 only license so other
people can use it.

## Why Use It?

If you only have one or two Gentoo installations under your responsibility then
Tree-Sinker is not for you. If you are considering or already have a local
binhost to make things easier then Tree-Sinker is for you.

Tree-Sinker works by having the `tree-packer` command store a squashfs and a
checksum file into a chosen directory after `emaint sync` is run. You can then
use a web server to share the chosen directory. The clients will use the
`tree-sinker` command on each client to then download, confirm the checksum,
and remount each configured tree during boot and overnight.

## To use

### Clients

- Add a line like
`/var/db/repos/{REPO}.sqfs /var/db/repos/{REPO} squashfs ro,noatime 0 0` to your
`/etc/fstab` file.
- Add `auto-sync = no` to each repo in `/etc/portage/repos.conf` you are
managing with Tree-Sinker.
- Copy `/usr/share/doc/tree-sinker/example-tree-sinker.ini` to
`/etc/tree-sinker.ini` and modify the server, path, and repos_dir directives to
match your local setup.
- Enable and start the `tree-sinker@{REPO}.timer` for each squashed portage tree
that you want to use. `systemctl enable --now tree-sinker@{REPO}.timer`
- Start your first synchronization with
`systemctl start tree-sinker@{REPO}.service`
- Enjoy

### Server

- Symlink `tree-packer` into `/etc/portage/postsync.d`
- Copy `/usr/share/doc/tree-sinker/example-tree-packer.ini` to
`/etc/tree-packer.ini` and set the htdocs directive to point to where you want
the portage trees stored on the webserver.
- Configure your chosen webserver to serve the directory you picked. Directory
listing is recommended in case you need to manually grab a file but it is not
required for `tree-sinker` to work.

## I use OpenRC not SystemD

You will need to add a cron entry for `tree-sinker {REPO}` for each repo that
you want synchronized. The configuration file changes are the same. If you want
`tree-sinker` to run on boot up then you will need to configure that manually.

## Current status.

A complete rewrite into golang is ongoing in the alternative_languages/golang
branch. It is not currently useable but will significantly improve error
handling and cleaning up the "htdocs" folder.

### TODOS:
The EntryMetadata structure was designed from the point of the tree-packer
command without any consideration for repository management within
the repository.
It needs to be renamed to something like packerentry.

tree-packer should hand this structure and the temporary directory name to a
new item that manages the repository entries and their associated files.

the repository entries manager should handle moving the file into its final
location and updating the repository metadata accordingly.

## Dependencies

### Direct
- Go 1.27.4 or later
- [github.com/alexflint/go-arg v1.6.1](https://github.com/alexflint/go-arg/)
- [github.com/pelletier/go-toml/v2 v2.4.3](https://github.com/pelletier/go-toml/v2)
- [golang.org/x/crypto v0.59.0](https://golang.org/x/crypto)

### Indirect
- [github.com/alexflint/go-scalar v1.2.0](https://github.com/alexflint/go-scalar)
- [golang.org/x/sys v0.50.0](https://golang.org/x/sys)

## Notes and Brain downloads

This is where I stash notes about parts of the program including algorithm
snippets or other ideas.

### Areas for improvement

- The error handling definitely needs some work.
