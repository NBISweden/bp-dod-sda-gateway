// Package metadata_models file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.annotator.xsd
// Annotator metadata is only present in v3.0.0
package metadata_models

import "encoding/xml"

type AnnotatorSet struct {
	XMLName    xml.Name    `xml:"ANNOTATOR_SET"`
	Annotators []Annotator `xml:"ANNOTATOR"`
}

type Annotator struct {
	ObjectType
	Attributes *NullableAttributes `xml:"ATTRIBUTES"`
}
