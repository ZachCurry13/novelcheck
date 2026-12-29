# Backing up and restoring NovelCheck

NovelCheck keeps everything it knows (ratings, Nightstands, settings, reading, who may do what) in **one file**, `novelcheck.db`, in its data folder. Your books are not in it: they stay in Calibre, Audiobookshelf and on the e-readers.

## The daily copy

Every day (the first a few minutes after NovelCheck starts) it writes a clean copy to the `backups` folder of its data folder, named `novelcheck-YYYY-MM-DD.zip`, with `novelcheck.db` inside, and keeps the last seven. Zipped, a copy takes about a quarter of the room, and each one is read back after it was written. (Copies made before version 2.1.112 are plain `.db` files; they are listed too, and go as the new ones come.) **Health** (in the menu) lists them, has **Back up now**, and lets the main admin download one.

A copy on the same disk does not help if the disk fails. Download one now and then (Health → Download) and keep it somewhere else.

## Restoring

1. Stop NovelCheck.
2. Unzip the backup. There is one file in it, `novelcheck.db`.
3. In the data folder, rename the current `novelcheck.db` (keep it). If there is a `novelcheck.db-wal` or `novelcheck.db-shm` beside it, move them away as well: they belong to the old file and can damage the restored one. Then put the `novelcheck.db` from the backup there.
4. Start NovelCheck. Everything is as it was on that day. (Anything done since is lost: ratings made, books added to Nightstands.)

If NovelCheck is on TrueNAS, the data folder is the dataset you gave it for `/data`.

## What a backup holds

Everyone's settings and sign-in details (passwords are stored hashed, not readable). That is why only the main admin can download one.
