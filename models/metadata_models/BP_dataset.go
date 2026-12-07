// Package metadata_models: file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.dataset.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.dataset.xsd
package metadata_models

import "encoding/xml"

type DatasetSet struct {
	XMLName xml.Name  `xml:"DATASET_SET"`
	Dataset []Dataset `xml:"DATASET"`
}

type Dataset struct {
	ObjectType
	Title     string `xml:"TITLE"`
	ShortName string `xml:"SHORT_NAME"`
	// Description is optional in v2.0.0, required in v3.0.0
	Description              *string  `xml:"DESCRIPTION"`
	Version                  string   `xml:"VERSION"`
	MetadataStandard         string   `xml:"METADATA_STANDARD"`
	DatasetOwnerContactEmail *string  `xml:"DATASET_OWNER_CONTACT_EMAIL"`
	DatasetType              []string `xml:"DATASET_TYPE"`
	// BigpictureNode is only present in v3.0.0, where it is required. See BigpictureNode* constants for allowed values
	BigpictureNode        *string     `xml:"BIGPICTURE_NODE,omitempty"`
	ImageRef              []Reference `xml:"IMAGE_REF"`
	AnnotationRef         []Reference `xml:"ANNOTATION_REF"`
	ObservationRef        []Reference `xml:"OBSERVATION_REF"`
	ComplementsDatasetRef []Reference `xml:"COMPLEMENTS_DATASET_REF"`
	// LandingPageRef is only present in v3.0.0
	LandingPageRef *Reference          `xml:"LANDING_PAGE_REF,omitempty"`
	Attributes     *NullableAttributes `xml:"ATTRIBUTES"`
}

// Controlled vocabulary for Dataset.BigpictureNode (v3.0.0)
const (
	BigpictureNodeCancer        = "Cancer node"
	BigpictureNodeClinicalTrial = "Clinical trial node"
	BigpictureNodeLiver         = "Liver node"
	BigpictureNodeNonClinical   = "Non-Clinical node"
	BigpictureNodeLung          = "Lung node"
	BigpictureNodeRenal         = "Renal node"
	BigpictureNodeSkin          = "Skin node"
	BigpictureNodeOther         = "Other"
)
