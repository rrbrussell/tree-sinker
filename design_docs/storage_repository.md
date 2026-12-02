# Storage Repository

Tree-Sinker needs somewhere to store the squashfs and checksum files that it
creates.
These files also need to be easy to sort through for several maintenance tasks.
The current method of just dumping a bunch of squashfs and blake2b checksums
into a directory makes management difficult.

## What information do I need in the repositories management files?

Mostly I need to keep track of the squashfs files, their sizes and checksums.
The BSD format checksum lines looks likes a good basis for a basic statement
format.

The format is `VERB (entry) = DATA` or `VERB = DATA`.

The recognized VERBs with entries are:
- BLAKE2b: This verb requires a 128 character hex string as the DATA.
- SIZE: This verb requires an integer which stores the size of the squashfs
file.

The recognized VERBs without entries are:
- LATEST: The most recently created entry in the repository.
- REPOSITORY: The key prefix that identifies entries belonging to this
repository.

The entry verbs should be group by entry and the entries should be sorted in
decending, most recent first, order.

## Directory layout.

The general directory layout will look like:

    STORAGE_ROOT=/var/lib/tree-sinker
    PUBLIC={STORAGE_ROOT}/public
    PRIVATE={STORAGE_ROOT}
    {PUBLIC}/{REPOSITORY KEY PREFIX}/Metadata
    {PUBLIC}/{REPOSITORY KEY PREFIX}/{YEAR}/{MONTH}/{ENTRY SQUASHFS FILE}
    {PUBLIC}/{REPOSITORY KEY PREFIX}/{YEAR}/{MONTH}/{ENTRY CHECKSUM FILE}

The public directory mentioned above should be served by your chosen webserver.
Directory indexes are optional but they are recommended.
