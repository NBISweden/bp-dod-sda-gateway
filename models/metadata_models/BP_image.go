// Package metadata_models: file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.image.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.image.xsd
package metadata_models

import "encoding/xml"

type ImageSet struct {
	XMLName xml.Name `xml:"IMAGE_SET"`
	Images  []Image  `xml:"IMAGE"`
}

type Image struct {
	ObjectType
	// ImageOf is specified as maxOccurs="unbounded" in v2.0.0 xsd files (but described to only support 1 value), and maxOccurs="1" in v3.0.0
	ImageOf    Reference          `xml:"IMAGE_OF"`
	ImageType  ImageTypeChoice    `xml:"IMAGE_TYPE"`
	Files      ImageFiles         `xml:"FILES"`
	Attributes NullableAttributes `xml:"ATTRIBUTES"`
}

type ImageFile struct {
	FileBaseType
	FileType string `xml:"filetype,attr"`
}

type ImageFiles struct {
	Files []ImageFile `xml:"FILE"`
}

type ImageTypeChoice struct {
	WSIImage   *string `xml:"WSI_IMAGE,omitempty"`
	GrossImage *string `xml:"GROSS_IMAGE,omitempty"`
}
