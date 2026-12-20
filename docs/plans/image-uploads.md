# Image Uploads (Neon Object Storage)

| | |
|---|---|
| **Version** | 1.1 |
| **Status** | Done |
| **Date Created** | 2026-12-20 |
| **Last Updated** | 2026-12-20 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-20 | Initial plan: upload endpoint to a public_read Neon bucket; Tavern PNG import uploads its image as the avatar |
| 1.1 | 2026-12-20 | Header: status set to Done after the production deploy (commit 18d36a9) and local end-to-end checks passed. |

## Problem Statement

Every image field (character avatar and cover, persona avatar, script
image) only took a pasted URL. Importing a Tavern PNG filled the definition
but left the avatar empty, although the card *is* the avatar image.

## Definition of Done

- Neon bucket `kepler-media` (`public_read`) on branch `main` of project
  `keplerai`; objects readable by URL, writable only with the API's
  credential.
- `POST /api/v1/uploads` (auth, multipart field `file`, `kind` =
  `avatar` | `cover` | `persona` | `script`) stores the image and returns
  `{ url, key, width, height, bytes }`.
- Server checks: at most 4 MB (under Vercel's 4.5 MB request limit),
  content sniffed as PNG, JPEG, WebP or GIF, decodes as an image of at most
  4096 × 4096. Anything else is refused. Keys are
  `u/<user_id>/<kind>/<random>.<ext>`; the client never chooses a key.
- The browser downsizes before upload (longest side 1280 px for avatars and
  script images, 1920 px for covers) and re-encodes to WebP, which also drops
  the character JSON embedded in Tavern cards.
- Character editor: avatar and cover get an upload button with preview and
  keep "or paste a URL". Importing a Tavern PNG uploads the card image as the
  avatar automatically. Persona and script image fields get the same control.
- Storage settings come from env (server secrets, not user settings):
  `STORAGE_ENDPOINT`, `STORAGE_REGION`, `STORAGE_BUCKET`,
  `STORAGE_ACCESS_KEY_ID`, `STORAGE_SECRET_ACCESS_KEY`. Without them the
  endpoint answers 503 and the UI falls back to URL paste.

## Feature Description

The API owns uploads: it validates, names and writes the object with the S3
API (path-style, Neon endpoint). Public URLs are
`<endpoint>/<bucket>/<key>`. Old objects are not deleted when an image is
replaced (no orphan cleanup yet).

## Impacted Files

- `[NEW] backend/src/service/external/object_storage.go` — S3 PutObject
  client. Reuse check: `external/` held only the LLM and safe HTTP clients;
  no storage client existed.
- `[NEW] backend/src/service/upload/upload_service.go` — validation and key
  naming. Reuse check: no upload logic existed in any service.
- `[NEW] backend/src/http/handlers/upload/handler.go`, route in `routes/router.go`.
- `backend/src/app/bootstrap.go`, `backend/src/service/index.go` — wire the client.
- `backend/.env.example` — storage variables.
- `[NEW] frontend/components/media/ImageField.tsx` — upload + preview + URL
  paste. Reuse check: `CharacterArt` only displays images.
- `[NEW] frontend/lib/image.ts` — canvas downscale to WebP.
- `frontend/http/client.ts`, `frontend/components/character/CharacterEditor.tsx`,
  `frontend/app/personas/page.tsx`, `frontend/components/script/ScriptEditor.tsx`.
- `[NEW] backend/test/service/upload/upload_service_test.go`.

## Code Shape

```go
// service/external/object_storage.go
type ObjectStorage struct { /* s3 client, bucket, publicBase */ }
func NewObjectStorage(cfg StorageConfig) (*ObjectStorage, error)
func (s *ObjectStorage) Put(ctx context.Context, key, contentType string, body []byte) (url string, err error)

// service/upload/upload_service.go
type Store interface { Put(ctx context.Context, key, contentType string, body []byte) (string, error) }
type UploadService struct { Store Store } // Store nil = uploads disabled
type Result struct { URL, Key string; Width, Height, Bytes int }
func (s *UploadService) Image(ctx context.Context, userID int64, kind string, data []byte) (Result, error)
```

Call flow: `POST /uploads` → `uploadhandler.Image` (reads ≤ 4 MB) →
`UploadService.Image` (sniff, decode config, key) → `ObjectStorage.Put`.

## UI/UX Changes (Lo-Fi)

```
Gambar
[ avatar preview ]  [ Unggah gambar ]  atau  [ https://… ]
                    PNG, JPG, WebP · diperkecil otomatis
```

## Verification Plan

- Unit tests: refuses non-images, oversized files and huge dimensions; key
  format; disabled store gives a 503-class error.
- Build and lint; browser: Tavern import shows the uploaded avatar.
- Production: upload from the editor, open the returned URL.
