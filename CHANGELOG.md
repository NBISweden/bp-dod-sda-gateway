# Changelog - Sensitive Data Archive

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-07

### Added
- Support for Metadata Standard v3.0.0, origin datasets of both v2.0.0 and v3.0.0 are supported
- Go representation of the new v3.0.0 annotator, ontology and annotation_task xsd structures

### Changed
- On demand datasets are generated using Metadata Standard v3.0.0
- Encrypted file checksums are no longer included in on demand dataset image metadata
- Origin datasets with an unsupported metadata standard version, or with image files lacking an unencrypted checksum, are skipped during sync
- Simplify on demand dataset entity selection by indexing origin dataset entities by accession
- Origin datasets whose metadata fails to parse, or which are not found in the metadata submitter, are skipped during sync instead of blocking the sync of subsequent datasets. Transient errors, e.g. connection errors, are still retried

### Fixed
- Aliases of observations linked to biological beings or cases were not replaced with accessions in on demand datasets
- Building an on demand dataset modified the origin dataset metadata
- Data race on origin dataset sync in progress flag, and triggering a sync could block until an ongoing sync finished
- Attributes equality check sorted attributes in place and did not handle duplicate tags
- Nullable values equality check ignored the nil flag
- Fix possible panic if origin dataset rems entry has zero or more rems entities during syncing
- Users requesting an existing on demand dataset while it was being released could miss the notification email

## [0.1.3] - 2026-11-30

### Changed 
- Add dataset accession id in download_path for files during dataset creation

## [0.1.2] - 2026-11-30

### Changed
- Configure to omit redundant span in otelsql lib

## [0.1.1] - 2026-11-23

### Changed
- Upgrade dependencies to latest versions

## [0.1.0] - 2026-11-23

### Added
- Add initial implementation of Dataset On Demand sda middleware
