// Package metadata_models file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.annotation_task.xsd
// Annotation task metadata is only present in v3.0.0
package metadata_models

import "encoding/xml"

type AnnotationTaskSet struct {
	XMLName         xml.Name         `xml:"ANNOTATION_TASK_SET"`
	AnnotationTasks []AnnotationTask `xml:"ANNOTATION_TASK"`
}

type AnnotationTask struct {
	ObjectType
	Files      *NullableAnnotationTaskFiles `xml:"FILES"`
	Attributes *NullableAttributes          `xml:"ATTRIBUTES"`
}

type AnnotationTaskFiles struct {
	Files []AnnotationTaskFile `xml:"FILE"`
}

type AnnotationTaskFile struct {
	FileBaseType
	// FileType is one of "pdf", "txt", "md"
	FileType string `xml:"filetype,attr"`
}

// NullableAnnotationTaskFiles represents the nillable FILES element of an AnnotationTask
type NullableAnnotationTaskFiles struct {
	Value *AnnotationTaskFiles
	Nil   bool
}

func (n *NullableAnnotationTaskFiles) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if n.Nil {
		start.Attr = append(start.Attr,
			xml.Attr{
				Name: xml.Name{
					Local: "xmlns:xsi",
				},
				Value: "http://www.w3.org/2001/XMLSchema-instance", // nolint:revive
			},
			xml.Attr{
				Name: xml.Name{
					Local: "xsi:nil",
				},
				Value: "true",
			},
		)

		if err := e.EncodeToken(start); err != nil {
			return err
		}

		return e.EncodeToken(start.End())
	}

	if n.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*n.Value, start)
}

func (n *NullableAnnotationTaskFiles) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			n.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v AnnotationTaskFiles
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	n.Value = &v

	return nil
}
