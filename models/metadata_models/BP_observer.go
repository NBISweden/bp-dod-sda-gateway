// Package metadata_models: file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.observer.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.observer.xsd
package metadata_models

import "encoding/xml"

type ObserverSet struct {
	XMLName   xml.Name   `xml:"OBSERVER_SET"`
	Observers []Observer `xml:"OBSERVER"`
}

type Observer struct {
	ObjectType
	// ObserverType is only present in v2.0.0, where it is required, removed in v3.0.0
	ObserverType *string             `xml:"OBSERVER_TYPE,omitempty"`
	Attributes   *NullableAttributes `xml:"ATTRIBUTES"`
}
