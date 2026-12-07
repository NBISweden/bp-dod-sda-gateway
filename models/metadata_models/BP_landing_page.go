// Package metadata_models: file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.landing_page.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.landing_page.xsd
package metadata_models

import "encoding/xml"

type LandingPageSet struct {
	XMLName      xml.Name      `xml:"LANDING_PAGE_SET"`
	LandingPages []LandingPage `xml:"LANDING_PAGE"`
}

type LandingPage struct {
	ObjectType
	DatasetRef       Reference           `xml:"DATASET_REF"`
	RemsAccessLink   *string             `xml:"REMS_ACCESS_LINK"`
	SampleImageFiles SampleImageFiles    `xml:"SAMPLE_IMAGE_FILES"`
	Attributes       *NullableAttributes `xml:"ATTRIBUTES"`
}

type SampleImageFiles struct {
	SampleImageFiles []SampleImageFile `xml:"SAMPLE_IMAGE_FILE"`
}

type SampleImageFile struct {
	FileBaseType
	Filetype string `xml:"filetype,attr"`
}
