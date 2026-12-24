# `POST /api/v1/rename/names`

Names files that aren't in the library yet, by the owner's rename templates. The holodex-cli
command `holo title` calls it. The rules are in the [file rename spec](../specs/file-rename.md),
P0-16; this page is the wire contract.

Owner only: send the admin token in `X-Admin-Token`. The request works in every rename mode, changes
nothing in the database and never touches the disk.

## Request

```json
{
  "files": [
    {
      "filename": "a81f_final.mkv",
      "tags": { "Title": "Star Wars: Episode IV", "Artist": "Ada Lovelace", "Publisher": "Acme" },
      "matroska": "FUmpZo..."
    }
  ]
}
```

| Field | Value |
|---|---|
| `filename` | The file's name with its extension. No folder. |
| `tags` | The file's object from `exiftool -j`. Extra keys such as `SourceFile` are ignored. |
| `matroska` | Matroska only: the raw Info and Tags elements of the Segment, each with its ID and size, joined in file order and base64-encoded. exiftool mixes tags of the video, its tracks and its collection; these bytes let the server tell them apart. Leave it out for a file that can't be walked. Bytes the server can't walk are ignored. |

Limits: 1 to 200 files, 16 MiB for the whole body, and 1 MiB of decoded `matroska` per file.

## Response

`files` has one answer per file, in the order sent.

```json
{
  "files": [
    {
      "filename": "a81f_final.mkv",
      "reason": "will-rename",
      "name": "[Acme] Star Wars- Episode IV (Ada Lovelace).mkv"
    }
  ]
}
```

| `reason` | Meaning | Also sent |
|---|---|---|
| `will-rename` | Rename the file to `name`. | `name` |
| `already-named` | The file keeps its name. | `name` |
| `no-template` | No template has a value for all its required tokens. | |
| `placeholder-title` | The title tag is `Unknown`. | `token`, `values` |
| `has-other-values` | There is no title tag, and the name already holds values besides a title. | `token`, `values`, `parsed` |
| `wont-read-back` | The name would be read as other values. | `name`, `token`, `values`, `parsed` |
| `bad-name` | No file may have the name. `bad_name` says why, such as `too-long` or `reserved`. | `name`, `bad_name`, `token`, `values` |
| `tags-too-large` | `matroska` is over its limit. | |

**Only `will-rename` is a go-ahead.** On a refusal, `name` is the name that was refused.

- `token` and `values` are the template token and the values that caused a refusal. Values are as
  written in the name, so `:` has already become `-`. For `has-other-values` they are the values read
  from the current name.
- `parsed` is what the name reads as, by token.
- `title_from_filename` is `true` when the file has no title tag, so its name was used as the title.

The server doesn't check for clashes: two files can get the same name, or a name another file in the
folder has. The caller settles those.

## Errors

| Status | When |
|---|---|
| 400 | The body isn't valid, holds no files or more than 200, or a `filename` is empty, too long or contains a path separator. |
| 401 | The admin token is missing or wrong. |
| 409 | No rename templates are set. |
| 413 | The body is over 16 MiB. |
| 503 | Renaming isn't configured on this server. |

A server from before this route existed answers 404 or 405.
