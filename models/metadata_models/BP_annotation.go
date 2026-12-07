// Package metadata_models file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.annotation.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.annotation.xsd
package metadata_models

import "encoding/xml"

type AnnotationSet struct {
	XMLName    xml.Name     `xml:"ANNOTATION_SET"`
	Annotation []Annotation `xml:"ANNOTATION"`
}

type Annotation struct {
	ObjectType
	ImageRef Reference       `xml:"IMAGE_REF"`
	Files    AnnotationFiles `xml:"FILES"`
	// AnnotatorRef is only present in v3.0.0, where at least one is required
	AnnotatorRef []Reference `xml:"ANNOTATOR_REF,omitempty"`
	// OntologyRef is only present in v3.0.0, where it is required
	OntologyRef *Reference `xml:"ONTOLOGY_REF,omitempty"`
	// TaskRef is only present in v3.0.0, where it is required
	TaskRef *Reference `xml:"TASK_REF,omitempty"`
	// ParentAnnotationRef is only present in v3.0.0, where it is optional
	ParentAnnotationRef *NullableReference `xml:"PARENT_ANNOTATION_REF,omitempty"`
	Attributes          NullableAttributes `xml:"ATTRIBUTES"`
}

type AnnotationFiles struct {
	Files []AnnotationFile `xml:"FILE"`
}

type AnnotationFile struct {
	FileBaseType
	// FileType is one of "dcm", "json" in v2.0.0, and "geojson" in v3.0.0
	FileType string `xml:"filetype,attr"`
}
