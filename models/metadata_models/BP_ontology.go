// Package metadata_models file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.ontology.xsd
// Ontology metadata is only present in v3.0.0
package metadata_models

import "encoding/xml"

type OntologySet struct {
	XMLName    xml.Name   `xml:"ONTOLOGY_SET"`
	Ontologies []Ontology `xml:"ONTOLOGY"`
}

type Ontology struct {
	ObjectType
	Files      OntologyFiles       `xml:"FILES"`
	Attributes *NullableAttributes `xml:"ATTRIBUTES"`
}

type OntologyFiles struct {
	// File is specified as maxOccurs="1" in the xsd
	File OntologyFile `xml:"FILE"`
}

type OntologyFile struct {
	FileBaseType
	// FileType is "json"
	FileType string `xml:"filetype,attr"`
}
