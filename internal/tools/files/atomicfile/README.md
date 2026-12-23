# Atomic file creation

Writes an unnamed temporary file in the destination directory using Linux `O_TMPFILE`. The destination receives the completed file through `linkat`, which refuses an existing name. Restricted workers open the parent directory without following symlinks.
