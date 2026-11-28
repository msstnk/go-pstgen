# go-pstgen

**Motivation**

So your company just acquired another company, and you're scheduled to receive a mountain of PST files right before Day 1. You have to figure out how long the import will take, and you need to know before the cutover weekend. We've all been there, right?

**What it does**

`go-pstgen` generates dummy PST files from the [MS-PST] spec, and that's about all it does. The text is gibberish, but the sizes, folders and structure look like the real thing. Feed it a config, hit run, and a pile of fake mail pours out at over 1 GiB/s.

The repository also ships a second tool, [`go-pstprune`](#go-pstprune), which cuts folders such as `Recoverable-Items` out of existing PST files (for example Purview exports) before a migration.

**Who it's for**

- You need TB-class migration data to test an import, and you need it soon.
- You don't want to build the PST files by hand.
- You don't want real mailbox data anywhere near a test run.
- You want to know how many hours per TB the import takes before the cutover meeting, not during it.

**Features**

- Pure Go, no CGO. One binary for Linux and one for Windows.
- Purview-style folders: `Inbox`, `Sent Items`, `Deleted Items`, `Calendar` (meetings), `Recoverable-Items` (hyphenated, as Purview names it) with `Deletions`, `Purges`, `Versions`, `DiscoveryHolds` and `SubstrateHolds`.
- Mailbox sizes follow a normal (or log-normal) distribution and message sizes a log-normal one, with optional attachments.
- Files are split into `<UPN>.pst`, `<UPN>-2.pst`, ... when they get too big.
- Parallel workers, so 100 mailboxes finish in seconds.
- Set a `seed` and a fixed `end_date` and you get the same output every time (with the same version of the tool).
- Reads the generated PSTs back and writes the number of messages per folder and per file to `summary.tsv` (see [summary.tsv](#summarytsv)).
- `go-pstprune`: detach folders (e.g. `Recoverable-Items/*`) from real PST files in place and zero-fill their data, or just count the messages per folder (`--count-items`).

[MS-PST]: https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-pst/

---

## Install

All you need is Go 1.26 or later. No CGO. Install straight from GitHub, no clone required:

```sh
go install github.com/msstnk/go-pstgen/cmd/go-pstgen@latest
go install github.com/msstnk/go-pstgen/cmd/go-pstprune@latest   # optional, see go-pstprune below
```

The binaries land in `$(go env GOPATH)/bin` (or `$GOBIN` if set).

`go install` ships only the binary, so there is no `config.json` to go with it. Run `go-pstgen --init` to write a minimal one to the current directory (see [Place config.json](#place-configjson)), then edit it to taste (keys are described in [config.json](#configjson)). Leave out any key you don't need; the defaults apply.

## Build

Or build from a clone, one line per platform:

```sh
# Linux
CGO_ENABLED=0 go build -o bin/go-pstgen ./cmd/go-pstgen
CGO_ENABLED=0 go build -o bin/go-pstprune ./cmd/go-pstprune
# Windows
GOOS=windows CGO_ENABLED=0 go build -o bin/go-pstgen.exe ./cmd/go-pstgen
GOOS=windows CGO_ENABLED=0 go build -o bin/go-pstprune.exe ./cmd/go-pstprune
```

## Place config.json

Run `go-pstgen --init` to write a minimal `config.json` to the current directory (it refuses to overwrite an existing one). Or create one yourself, anywhere you like, and point `--config` at it when running `go-pstgen`.

Most runs only need a few keys. The file `--init` writes is for 24 mailboxes of about 100 MB on 8 cores (shortened here with `"..."`):

```json
{
  "mailboxes": [
    "user01@example.com",
    ...
    "user24@example.com"
  ],
  "mailbox_mean_mb": 100,
  "mailbox_stddev_mb": 20,
  "workers": 8
}
```

Details on all available keys are in the [config.json](#configjson) section below.

## Run

It defaults to `--config config.json`, so you can omit the flag.
```sh
bin/go-pstgen --config config.json
```

| Option | Description |
|---|---|
| `--config` | JSON config file (default `config.json`) |
| `--summary` | Where to write the item counts (default `summary.tsv`). Empty (`--summary ""`) turns it off |
| `--init` | Write a minimal `config.json` and exit |
| `--version` | Print the version (with the commit id) and exit |

Exit codes: `0` on success, `2` for a usage error (bad flags or arguments), `1` for any other error (a bad config, a failed mailbox, ...). `go-pstprune` uses the same codes.

### summary.tsv

After generating, `go-pstgen` reads every PST it wrote back and writes the number of messages per folder, one `file<TAB>folder<TAB>count` line per folder (same format as `go-pstprune --count-items`). A mailbox split into `<UPN>-2.pst`, ... gets lines for each part. Folders without messages are left out, and a parent does not include its subfolders' messages.

```
output/user01@example.com.pst	Inbox	1309
output/user01@example.com.pst	Sent Items	332
output/user01@example.com-2.pst	Inbox	1215
output/user01@example.com-2.pst	Sent Items	212
```

If the summary file already exists, `go-pstgen` stops with an error **before** generating anything and never overwrites it. Delete or rename it, or pick another name with `--summary`. If some mailboxes fail, the summary still lists the PSTs that were written and the exit code is 1.

## go-pstprune

`go-pstprune` cuts folders out of existing PST files. Purview exports almost always contain the hold area under `Recoverable-Items` (`Deletions`, `Purges`, `Versions`, `DiscoveryHolds`, `SubstrateHolds`, ...), and this is a pre-processing step to keep it from showing up after migration. It also works on the files `go-pstgen` generates, which makes it easy to try out.

```sh
go-pstprune --file 'output/*.pst' --path 'Recoverable-Items/*'
go-pstprune --dry-run --file 'output/*.pst' --path 'Recoverable-Items/*'   # report only
```

| Option | Description |
|---|---|
| `--file` | PST file or glob. Repeatable; extra arguments count as files too |
| `--path` | Folder path to prune. Repeatable; each segment is a case-insensitive glob |
| `--no-fill` | Detach only; do not zero-fill the blocks |
| `--dry-run` | Report what would be pruned without modifying anything |
| `--count-items` | Print the number of items per folder as TSV and exit. Read-only; `--path`, `--dry-run` and `--no-fill` are ignored |
| `--version` | Print the version (with the commit id) and exit |

Exit codes: `0` on success (including files with no match), `2` for a usage error, `1` for any other error.

### Counting items

`--count-items` lists how many messages each folder holds, one `file<TAB>folder<TAB>count` line per folder, on standard output. Folders with no messages are left out, and a parent does not include its subfolders' messages (`Inbox/MyFav` counts only in `Inbox/MyFav`, not again in `Inbox`). Folders below `Top of Personal Folders` are shown relative to it; others (e.g. `Recoverable-Items`) from the root. Only messages are counted (no folder-associated items), and the files are never modified.

```sh
go-pstprune --count-items --file 'output/*.pst'
```
```
output/user01@example.com.pst	Inbox	1100
output/user01@example.com.pst	Sent Items	1212
output/user01@example.com.pst	Recoverable-Items/Deletions	1111
```

### Pruning

For every matching folder it:

1. detaches the folder, its subfolders, messages and tables from the NBT (with a trailing `*`: the messages directly in the parent, and the matching rows of its contents tables, content counts and all),
2. removes the folder's row from the parent's hierarchy table, so no dangling folder is left behind, and clears the parent's `hasSubfolders` flag (in its properties and in its own table row) when no subfolder is left,
3. fills the blocks that only those nodes used with `0x00` and drops them from the BBT (skip with `--no-fill`).

Files are modified **in place**, so work on copies. Notes:

- `--file` and `--path` can be repeated. `--file` takes globs, and extra arguments are treated as files, so an unquoted `output/*.pst` works too.
- Each `--path` segment is a case-insensitive glob. Paths are tried from the root folder and from the top of the mailbox (`Top of Personal Folders`). A trailing `*` matches items as well as folders, like a file glob: `Recoverable-Items/*` prunes the subfolders and the messages directly in the folder, and keeps the (now empty) folder itself; `Recoverable-Items` prunes the folder too.
- Blocks still referenced by a node you keep are never touched. Files with no match are skipped (exit code 0); any other error makes the exit code 1 (see the exit codes above).
- `--dry-run` reports what would be pruned without writing. The root and the top-level folder cannot be pruned.
- The blocks are zero-filled and dropped from the BBT, but the AMaps, `ROOT.cbAMapFree` and the density list are not updated, so the file does not shrink and the zeroed space still counts as allocated. Outlook opened and saved pruned files in this state (see [Tested environments](#tested-environments)) without reclaiming it; compacting the file in Outlook is the expected way to get the space back, but that is not verified here. `cRef` of blocks shared with a node you keep is not decremented, which can only over-count references.
- Unicode PSTs only (wVer 23 or higher; ANSI files are rejected). Files with wVer 37, written by Outlook builds that support Windows Information Protection, are read like wVer 23, but data protected that way cannot be read, and no such file has been tested.
- Verification is limited (see [Tested environments](#tested-environments)). Importing pruned files with a migration tool is not verified, so test the pruned output in your target environment before relying on it.

## config.json

Leave a key out and you get the default from the table below. A key that doesn't exist is an error, so typos don't slip by.

| Key | Default | Description |
|---|---|---|
| `output_dir` | `"./output"` | Output directory. Files are written flat as `<output_dir>/<UPN>.pst` (`<UPN>-2.pst`, `<UPN>-3.pst` ... when split) |
| `mailboxes` | `["user01@example.com"]` | List of UPNs of the mailboxes to generate (empty is an error). A UPN is used as the file name after replacing `\ / : * ? " < > \|` and control characters with `_` and stripping trailing dots and spaces (an empty result becomes `_`), so such a UPN does not match its file name. Names that collide after this, or with a split suffix (`x` and `x-2`), are rejected |
| `mailbox_mean_mb` | `1000` | Mean mailbox size in MB (greater than 0). A sampled size is clamped to between the larger of 10% of the mean and 1 MB, and 10 times the mean |
| `mailbox_stddev_mb` | `200` | Standard deviation of the mailbox size (MB). Ignored when `mailbox_log_variance` is set |
| `mailbox_log_variance` | `null` | If set (greater than 0), mailbox sizes follow a log-normal distribution with this log variance instead of the normal one: a long tail toward large mailboxes while the mean stays `mailbox_mean_mb` (`mailbox_stddev_mb` is ignored). Around `1.0`-`1.3` looks realistic, but the spread of file sizes gets wide, so handle with care. If `null`, the normal distribution is used |
| `workers` | number of CPUs | Parallelism (values below 1 become 1; capped at the number of mailboxes) |
| `total_messages` | `0` | Number of messages per mailbox. If 0 or less, messages are generated until the size target is reached |
| `min_size_kb` | `1` | Minimum size of a message (KB, at least 1) |
| `max_size_kb` | `10240` | Maximum size of a message (KB, at least `min_size_kb`, at most `262144`). Memory use grows with it: the shared text pool is about 3.2 times this |
| `mean_size_kb` | `150` | Mean message size in KB (between `min_size_kb` and `max_size_kb`), measured as `PidTagMessageSize` (see [Generation rules](#generation-rules)). The mean attachment size is derived from it |
| `log_variance` | `0.5` | Log variance of the attachment size |
| `body_mean_kb` | `10` | Mean body size in KB. Must be smaller than `mean_size_kb` (ignored when `attachment_ratio` is 0, where the body takes the whole mean) |
| `body_log_variance` | `1.0` | Log variance of the body size |
| `attachment_ratio` | `0.3` | Fraction of messages with an attachment (0 to 1) |
| `seed` | `null` | Random seed. If `null`, the current time is used. The same seed and the same `end_date` give the same output, only within one version (with the default empty `end_date`, message dates and meeting placement change with the run time); reproducibility across versions is not guaranteed |
| `crypt_method` | `"permute"` | PST encryption method: `none` / `permute` / `cyclic` |
| `holds_ratio` | `1.0` | Fraction of mailboxes (0.0-1.0) that have the hold folders `Purges`, `Versions`, `DiscoveryHolds` and `SubstrateHolds` (holds are in effect). The other mailboxes get no such folders, and their share of messages is spread over the other folders |
| `end_date` | `""` (run time) | Latest message date. RFC 3339 (`2026-03-31T12:00:00Z`) or `YYYY-MM-DD` (end of that day, UTC). If empty, the run time is used |
| `range_days` | `365` | Messages are dated uniformly within this many days before `end_date` (at least 1) |
| `calendar_days_ahead` | `14` | Meetings in `Calendar` start between `range_days` days before and this many days after `end_date` (0 or more) |
| `split_size_mb` | `10240` | Maximum size of one PST file (MB). Output moves to the next file once the limit is expected to be exceeded. If 0 or less, files are not split |

The defaults are tuned to work as they are: `mean_size_kb`, `attachment_ratio` and `mailbox_*` are normally all you need to touch. The body and attachment size keys (`body_mean_kb`, `body_log_variance`, `log_variance`) are for fine-tuning only.

Here's an example with every key set (everything except `mailboxes`, `workers` and `seed` is the default):

```json
{
  "output_dir": "./output",
  "mailboxes": ["user01@example.com", "user02@example.com"],
  "mailbox_mean_mb": 1000,
  "mailbox_stddev_mb": 200,
  "mailbox_log_variance": null,
  "workers": 4,
  "total_messages": 0,
  "min_size_kb": 1,
  "max_size_kb": 10240,
  "mean_size_kb": 150,
  "log_variance": 0.5,
  "body_mean_kb": 10,
  "body_log_variance": 1.0,
  "attachment_ratio": 0.3,
  "seed": 12345,
  "crypt_method": "permute",
  "holds_ratio": 1.0,
  "end_date": "",
  "range_days": 365,
  "calendar_days_ahead": 14,
  "split_size_mb": 10240
}
```

## Generated messages

### Example

The text is gibberish, but word lengths and letter frequencies match real English—so at a glance, it looks legitimate.

```
Message-ID: <3f9a1c07-5be2-04d1-9e6a-7c21d8f04b3e@contoso.com>
Date: Tue, 11 Mar 2026 04:27:51 +0000
From: Tenos Hwarle <tenos.hwarle42@contoso.com>
To: Ota Mirsen <ota.mirsen7@example.org>, Eadrin Sot <eadrin.sot88@example.com>
Cc: Nialer Coth <nialer.coth15@corp.test>
Subject: Wen ariset tho delanhe sor.
MIME-Version: 1.0
X-Mailer: Microsoft Outlook 16.0
X-Priority: 3 (Normal)
Content-Type: text/plain; charset=UTF-8

Hes ronetal ost aw ferind thae lo minret cas. Dorte en the sialy rot hamse ec veron. Ilt aste mo tirean pe hos donwerl.
Fane so rhet idatin wos ce lerath nod ah. Tre orsen ...

[Attachment] k3f0q9z1m7wa.attach (application/octet-stream)
```

### Generation rules

**Folder layout and distribution**

```
Top of Personal Folders
├── Inbox              36%
├── Sent Items         22%
├── Deleted Items      14%
├── Calendar            5%
└── Recoverable-Items   (no messages of its own)
    ├── Deletions       8%
    ├── Purges          5%
    ├── Versions        4%
    ├── DiscoveryHolds  3%
    └── SubstrateHolds  3%
```

`Deletions` is user-visible (Recover Deleted Items). `Purges`, `Versions`, `DiscoveryHolds` and `SubstrateHolds` are hidden from users and exist only on mailboxes under a hold; each mailbox gets them with probability `holds_ratio`. The ones that don't get them simply skip those folders, and the other weights scale up to fill the gap.

Each message lands in a random folder according to the weights above, and inside a folder the messages are sorted oldest first (`Calendar`: by start time).

`Calendar` (`IPF.Appointment`) holds single, non-recurring meetings (`IPM.Appointment`, shown as busy, already accepted) organized by the sender, with To / Cc as the attendees. Each starts on the half hour between 01:00 and 23:00 UTC and ends by midnight; the length is 30, 60 or 120 minutes (30% / 65% / 5%). The location is a random string. Like a calendar item in a Purview export, it also carries a GlobalObjectId, a UTC time zone and the usual default sequence, proposal and recurrence fields. The size, subject, body, people and attachments follow the same rules as mail, and the item is created 1 hour to 14 days before it starts (never after `end_date`).

**Splitting**

- When the next message would push the estimated file size past `split_size_mb`, the current file is closed and writing continues in `<UPN>-2.pst`, `<UPN>-3.pst` ... Every file holds at least one message.
- Every file has the same folder layout. Messages fill the first file first, in the folder and date order above.

**Counts and sizes**

- The target size of each mailbox is sampled from the normal distribution given by `mailbox_mean_mb` / `mailbox_stddev_mb`, or, if `mailbox_log_variance` is set, from a log-normal distribution with mean `mailbox_mean_mb`.
- A message is a body plus, with probability `attachment_ratio`, one attachment. Both sizes are log-normal: the body has mean `body_mean_kb` and log variance `body_log_variance`; the attachment has log variance `log_variance` and a mean derived so that the expected message size is exactly `mean_size_kb`.
- "Message size" as planned is modelled on `PidTagMessageSize`: 1024 + body bytes, plus attachment bytes + 512 when there is an attachment. The mean attachment size is therefore `(mean_size_kb − 1 KB − body_mean_kb) / attachment_ratio − 512 bytes`. For example, `mean_size_kb` 100, `body_mean_kb` 10 and `attachment_ratio` 0.1 give a mean attachment of about 890 KB (≈ 10 + 0.1 × 890 + 1 = 100).
- The total is clamped to `[min_size_kb, max_size_kb]`: an oversized message loses attachment bytes first, an undersized one gains body bytes.
- **Notice:** the smaller `attachment_ratio` is, the larger the mean attachment gets (`mean_size_kb` 100 and `attachment_ratio` 0.03 means about 3 MB). The tail beyond `max_size_kb` is then cut, and the realized mean message size comes out *below* `mean_size_kb`. Raise `max_size_kb` or lower `log_variance` if you need the mean to hold.
- The `PidTagMessageSize` actually written is the total length of the message's data blocks (the value ScanPST recomputes), so it is a few KB above the planned size for small messages. `PidTagAttachSize` of an attachment is the sum of the lengths of its property values (the attachment data plus about 200 bytes), again as ScanPST computes it.
- Each message also carries `PidTagConversationId` (0x3013: MD5 of the upper-cased subject, as in MS-OXOMSG) and `PidTagPstBodyPrefix` (0x6619: the first 496 UTF-16 units of the body, trailing white space trimmed). Outlook computes both when it opens a file and writes them into its contents tables only, which ScanPST then reports as rows that do not match their messages; having them in the messages avoids that.
- `PidTagMessageSize` is not the file size: each message takes roughly 5-7 KB more in the PST file (UTF-16 headers, tables, page and block overhead), and the mailbox size target is checked against `PidTagMessageSize` totals, so files come out a little larger than `mailbox_mean_mb` when messages are small.
- If `total_messages` > 0, exactly that many messages are generated; otherwise messages are generated until the total size reaches the target size.

**Header fields**

| Field | Rule |
|---|---|
| Date | Uniformly random within `range_days` days before `end_date` (UTC; defaults: 365 days before the run time). Sent time = received time |
| People | Display name is `Word Word` (each word capitalized); address is `word.word<1-99>@<domain>` |
| Domain | Chosen from `example.com`, `example.net`, `example.org` (RFC 2606), `corp.test`, `mail.test`, `mail.invalid`, `corp.example` (reserved TLDs `.test` / `.invalid` / `.example`, RFC 2606 / 6761) and `contoso.com` (Microsoft's sample domain). |
| From | 1 person |
| To / Cc | 1-5 people each |
| Subject | A sentence of 3-8 words (capitalized, ending with a period) |
| Message-ID | `<8-4-4-4-12 hex digits@sender's domain>` |
| Other | `MIME-Version`, `X-Mailer: Microsoft Outlook 16.0`, `X-Priority: 3 (Normal)` and `Content-Type: text/plain; charset=UTF-8` are always added. Message class is `IPM.Note` |

**Body**

- At startup, a pool of 200,000 words is built, and from it a sentence pool of 5-14-word sentences. A line break is inserted every 3-5 sentences.
- The body is cut from the sentence pool starting at a sentence start and extended to the end of a sentence (period).
- The body length is sampled independently of the attachment (see above); the character count is half the sampled byte size because it is stored as UTF-16.

**Attachments**

- At most one per message. The file name is 12 characters of `[a-z0-9]` + `.attach`, and the MIME type is `application/octet-stream`.
- The content is random ASCII made of alphanumerics, spaces and newlines.


## Tested environments

| What | Status |
|---|---|
| Generating PST files on Linux | Verified |
| Generating PST files on Windows | Verified |
| Importing the generated files in the Outlook for Microsoft 365 client | Verified |
| Microsoft Purview (PST import) | Partially verified |
| `go-pstprune` output passes the repository's strict PST verifier (generated files and an Outlook-created PST) | Verified |
| A 1 GB `go-pstprune` output opened and closed in the Outlook client (one file) | Verified |

The verifier in this repository checks the files go-pstgen generates, an Outlook-created reference PST and, once, a pruned file that Outlook had opened and saved. Passing it does not mean Outlook or a migration tool will accept the file. Outlook's own output also departs from the letter of the spec in places (for example, the padding after HNPAGEMAP can exceed the 0 to 63 bytes the spec describes), so the verifier does not enforce rules the spec does not state. It checks conformance as this project reads the spec, not acceptance by every consumer.

Tried it with another migration tool? PRs and issue reports are welcome.

## Development

```sh
make test        # about 5 s
make test-full   # also tries every damaged byte of the parsed structures (PST_CORRUPT_FULL=1), about 40 s; run it after changing a parser
```

The verifier's sanity check against a real Outlook-created PST needs one: set `PST_REF_FILE` to its path, or put it at `ref/ref_mailbox.pst`. Without it, those tests are skipped.

## Benchmark

Here's what generating 100 mailboxes took, with a mean of 100 MB, a standard deviation of 20 MB and 8 workers.

```json
{
  "mailboxes": ["user001@example.com", "...", "user100@example.com"],
  "mailbox_mean_mb": 100,
  "mailbox_stddev_mb": 20,
  "workers": 8,
  "seed": 12345
}
```

| Item | Result |
|---|---|
| Run time (3 runs) | 7.41 s / 7.53 s / 5.87 s |
| Total output size | 10.2 GiB (100 files) |
| Total messages | 68,089 |
| PST size (min / median / max) | 36.5 / 104.2 / 156.6 MB |
| Throughput | about 1.4 GiB/s |
| Peak memory usage (RSS) | about 190 MB |

## FAQ

**Q: The seller refuses to disclose their mailbox sizes. How do I set `mailbox_mean_mb`?**  
A: When the seller treats basic storage statistics like classified intelligence, look up their license tier. Exchange Online Plan 1 caps mailboxes at 50 GB; Plan 2, E3, and E5 cap them at 100 GB. Users treat storage limits as targets. Plug in a pessimistic baseline like `20000` (20 GB) or `40000` (40 GB), set `"mailbox_log_variance": 1.2` for the hoarders who never empty Deleted Items, and hand the resulting projected timeline to your PMO.

**Q: The PMO insists the cutover window is strictly 12 hours. Can `go-pstgen` help?**  
A: `go-pstgen` can produce files at over 1 GiB/s, but it cannot alter target-tenant throttling, your outbound internet pipe, or the laws of physics. Its primary function is providing the math that proves 12 hours is impossible on a Tuesday afternoon, rather than discovering it at 3:00 AM on Sunday during the cutover call.

**Q: Our migration vendor claims their tool handles 500 GB per hour. Should I trust that?**  
A: Vendors measure throughput in isolated lab environments with sequential, pristine files and zero API throttling. Populate `config.json` to generate 30 GiB PSTs for 100 mailboxes packed with 150 KiB messages, run an actual benchmark, and invite their account executive to watch the live throughput graph with you.

**Q: Why not request sanitized, real PST samples from the seller?**  
A: You can ask, but unless your M&A team somehow negotiated a clause in the SPA forcing their engineers to scrub production mailboxes for a pre-Day 1 test, they will never do this. Your best hope is that the seller's engineers also found `go-pstgen` and quietly run it on their end to get you off their back.

**Q: Can I use this to test edge cases in our migration tool?**  
A: No. `go-pstgen` is built strictly for throughput benchmarking and API concurrency testing. It does not simulate corrupt PST structures, duplicate Message-IDs, malformed MIME parts, or nested calendar exceptions. Those delightful edge cases will remain safely hidden until 3:00 AM on cutover night, exactly as you anticipated.

**Q: The email bodies are gibberish. Will our import tool reject them?**  
A: No. Import tools parse byte counts, headers, and folder nodes, not literary prose. The binary structure follows the MS-PST specification as this project reads it (see [Tested environments](#tested-environments)): valid UTF-16 encoding, legitimate MIME headers, and compliant node trees. Your migration tool will ingest them happily, and your DLP scanners will find absolutely nothing to report—unless the infinite monkey theorem kicks in and accidentally types out next quarter's board slides.

## License

[MIT](LICENSE)

### Microsoft specification and patents

This is an independent implementation, written from the publicly available [MS-PST]: Outlook Personal Folders (.pst) File Format Specification. It is not affiliated with or endorsed by Microsoft. Microsoft, Outlook and Purview are trademarks of Microsoft Corporation.

Section numbers in code comments (for example `[MS-PST] 2.2.2.7.5`) refer to the revision of 2025-02-18 (v20250218). `[MS-OXPROPS]` and `[MS-OXCDATA]` are cited for property definitions and the one-off EntryID. Section numbers can move between revisions, so check them against that revision.

- The MIT License covers only the code in this repository. It grants no rights under any Microsoft patent, copyright or trademark; Microsoft reserves them.
- [MS-PST] is covered by the [Microsoft Open Specification Promise](https://learn.microsoft.com/en-us/openspecs/dev_center/ms-devcentlp/1c24c7c8-28b0-4ce1-a47d-95fe1ff504bc), a personal promise to each implementer, not a license. It does not pass to downstream users through the MIT License; check its terms before redistributing or using this software commercially.
