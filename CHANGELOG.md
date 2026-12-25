# Changelog

## Unreleased — Knowledge OpenAPI Unified Release Breaking Update (2026-12)

Breaking OpenAPI `/v1` knowledge contract changes (module path unchanged; no `/v2` tag):

- `GET /v1/datasets`: removed `DatasetFormatType` / `DatasetStatus` types and `format_type` request field. `Dataset` now returns `dataset_id, name, description, icon_uri, latest_version, latest_release_id, doc_count, slice_count` and only lists Enable datasets with an active latest release.
- `POST /v1/datasets/retrieve`: `RetrieveDatasetsReq.DatasetIDs` (`dataset_ids`) replaced by `Datasets []*DatasetRef` (`datasets`, 1..20 items; `version` defaults to `latest`, `draft` is rejected locally). Response adds `resolved []*ResolvedDataset` and `RetrievedChunk` now includes `context_content, version, release_id, manifest_hash`.
- Added `Datasets.ListVersions(ctx, *ListDatasetVersionsReq)` for `GET /v1/datasets/:dataset_id/versions` (active versions only, digits-only `dataset_id` validated locally).
- OpenAPI endpoints total is now 12 (11 existing + `GET /v1/datasets/:dataset_id/versions`).
