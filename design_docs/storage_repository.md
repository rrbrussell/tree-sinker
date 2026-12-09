# Storage Repository

Tree-Sinker needs somewhere to store the squashfs and checksum files that it
creates.
These files also need to be easy to sort through for several maintenance tasks.
The current method of just dumping a bunch of squashfs and blake2b checksums
into a directory makes management difficult.

## What information do I need in the repositories management files?

Mostly I need to keep track of the squashfs files, their sizes and checksums.
The metadata files are binary files. Defined by the follwing
[ABNF](https://en.wikipedia.org/wiki/Augmented_Backus%E2%80%93Naur_form) code.

    repository_metadata_file = rmf_hash magic_number format_version 
        repository_name_length repository_name_bytes number_of_entries
        [entry_list] ; if number_of_entries is 0 then entry_list will not exist
    entry_list = entry [entry]
    entry = timestamp entry_hash entry_file_size
    timestamp = 8OCTET ; 64 bit signed little endian integer
    entry_hash = 64OCTET; 512 bit hash written as a big endian array of bytes
    number_of_entries = 4OCTET ; 32 bit unsigned little endian integer
    repository_name_length = 2OCTET; 16 bit unsigned little endian integer
    repository_name_bytes = 1*OCTECT; the repository name in UTF-8 encoding
    ; must be repository_name_length long.
    rmf_hash = 64OCTET; 512 bit hash written as big endian array of bytes
    ; This hash covers the remaining contents of the file except for itself.
    ; To verify seek the read pointer by 64 bytes and then copy the file
    ; into the hashing algorithm.
    format_version = %x01
    magic_number = %x63ef759b;

The magic_number is the last 4 bytes of the md5sum for the string
"Tree-Sinker Repository Metadata File".

The entries should be sorted in
decending, most recent first, order.

## Directory layout.

The general directory layout will look like:

    STORAGE_ROOT=/var/lib/tree-sinker
    PUBLIC={STORAGE_ROOT}/public
    PRIVATE={STORAGE_ROOT}
    {PUBLIC}/{REPOSITORY NAME}/Metadata
    {PUBLIC}/{REPOSITORY NAME}/{YEAR}/{MONTH}/{ENTRY SQUASHFS FILE}
    {PUBLIC}/{REPOSITORY NAME}/{YEAR}/{MONTH}/{ENTRY CHECKSUM FILE}

The public directory mentioned above should be served by your chosen webserver.
Directory indexes are optional but they are recommended.
