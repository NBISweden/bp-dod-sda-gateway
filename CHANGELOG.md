# Changelog - Sensitive Data Archive

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Support for Metadata Standard v3.0.0, origin datasets of both v2.0.0 and v3.0.0 are supported
- Go representation of the new v3.0.0 annotator, ontology and annotation_task xsd structures

### Changed
- On demand datasets are generated using Metadata Standard v3.0.0
- Encrypted file checksums are no longer included in on demand dataset image metadata
- Origin datasets with an unsupported metadata standard version, or with image files lacking an unencrypted checksum, are skipped during sync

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
