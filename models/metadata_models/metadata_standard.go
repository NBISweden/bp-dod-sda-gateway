package metadata_models

import (
	"regexp"
	"strconv"
)

// MetadataStandardVersion is the major version of the Big Picture metadata standard (https://github.com/imi-bigpicture/bigpicture-metaflex)
type MetadataStandardVersion uint8

const (
	MetadataStandardVersionUnsupported MetadataStandardVersion = 0
	MetadataStandardVersion2           MetadataStandardVersion = 2
	MetadataStandardVersion3           MetadataStandardVersion = 3
)

// GeneratedMetadataStandard is the metadata standard version used for generated datasets
const GeneratedMetadataStandard = "3.0.0"

// metadataStandardPattern matches the VersionType2_0 ("2\.0\.\d+") and VersionType3_0 ("3\.0\.\d+") xsd patterns
var metadataStandardPattern = regexp.MustCompile(`^([23])\.0\.\d+$`)

// ParseMetadataStandardVersion parses the METADATA_STANDARD value of a dataset,
// returns MetadataStandardVersionUnsupported if the version is not supported
func ParseMetadataStandardVersion(s string) MetadataStandardVersion {
	matches := metadataStandardPattern.FindStringSubmatch(s)
	if matches == nil {
		return MetadataStandardVersionUnsupported
	}

	major, err := strconv.ParseUint(matches[1], 10, 8)
	if err != nil {
		return MetadataStandardVersionUnsupported
	}

	return MetadataStandardVersion(major)
}

func (v MetadataStandardVersion) Supported() bool {
	return v == MetadataStandardVersion2 || v == MetadataStandardVersion3
}
