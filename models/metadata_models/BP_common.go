// Package metadata_models: file contains go representation of xsd structure: https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v2.0.0/src/BP.common.xsd and https://github.com/imi-bigpicture/bigpicture-metaflex/blob/v3.0.0/src/BP.common.xsd
package metadata_models

import (
	"encoding/xml"
	"strconv"
)

type Reference struct {
	Alias     string `xml:"alias,attr"`
	Accession string `xml:"accession,attr,omitempty"`
}

type FileBaseType struct {
	Filename       string `xml:"filename,attr"`
	ChecksumMethod string `xml:"checksum_method,attr"`
	// Checksum is required in v2.0.0, optional in v3.0.0
	Checksum string `xml:"checksum,attr,omitempty"`
	// UnencryptedChecksum is optional in v2.0.0, required in v3.0.0
	UnencryptedChecksum string `xml:"unencrypted_checksum,attr,omitempty"`
}

// NullableReference represents a nillable bp:ReferenceType element
type NullableReference struct {
	Value *Reference
	Nil   bool
}

func (nr *NullableReference) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if nr.Nil {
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

	if nr.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*nr.Value, start)
}

func (nr *NullableReference) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			nr.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v Reference
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	nr.Value = &v

	return nil
}

type ObjectType struct {
	Alias     string `xml:"alias,attr"`
	Accession string `xml:"accession,attr,omitempty"`
}

type Attributes struct {
	StringAttributes      []StringAttribute      `xml:"STRING_ATTRIBUTE"`
	NumericAttributes     []NumericAttribute     `xml:"NUMERIC_ATTRIBUTE"`
	MeasurementAttributes []MeasurementAttribute `xml:"MEASUREMENT_ATTRIBUTE"`
	CodeAttributes        []CodeAttribute        `xml:"CODE_ATTRIBUTE"`
	SetAttributes         []SetAttribute         `xml:"SET_ATTRIBUTE"`
}

// Equal compares the attributes regardless of the order of the attributes, without modifying either of them
func (a *Attributes) Equal(compare *Attributes) bool {
	if compare == nil || a == nil {
		// Equal if both are nil
		return compare == a
	}

	return equalUnordered(a.StringAttributes, compare.StringAttributes, (*StringAttribute).Equal) &&
		equalUnordered(a.NumericAttributes, compare.NumericAttributes, (*NumericAttribute).Equal) &&
		equalUnordered(a.MeasurementAttributes, compare.MeasurementAttributes, (*MeasurementAttribute).Equal) &&
		equalUnordered(a.CodeAttributes, compare.CodeAttributes, (*CodeAttribute).Equal) &&
		equalUnordered(a.SetAttributes, compare.SetAttributes, (*SetAttribute).Equal)
}

// equalUnordered returns true if a and b contain equal elements regardless of order, duplicates are matched one to one
func equalUnordered[T any](a, b []T, equal func(x, y *T) bool) bool {
	if len(a) != len(b) {
		return false
	}

	matched := make([]bool, len(b))
	for i := range a {
		found := false
		for j := range b {
			if matched[j] || !equal(&a[i], &b[j]) {
				continue
			}
			matched[j] = true
			found = true

			break
		}
		if !found {
			return false
		}
	}

	return true
}

type StringAttribute struct {
	Tag   string          `xml:"TAG"`
	Value *NullableString `xml:"VALUE"`
}

func (sa *StringAttribute) Equal(compare *StringAttribute) bool {
	if (compare == nil && sa != nil) ||
		(compare != nil && sa == nil) {
		return false
	}
	if compare == nil {
		// Both have nil value
		return true
	}

	if compare.Tag != sa.Tag {
		return false
	}

	return sa.Value.Equal(compare.Value)
}

type NumericAttribute struct {
	Tag   string         `xml:"TAG"`
	Value *NullableFloat `xml:"VALUE"`
}

func (na *NumericAttribute) Equal(compare *NumericAttribute) bool {
	if (compare == nil && na != nil) ||
		(compare != nil && na == nil) {
		return false
	}
	if compare == nil {
		// Both have nil value
		return true
	}

	if compare.Tag != na.Tag {
		return false
	}

	return na.Value.Equal(compare.Value)
}

type MeasurementAttribute struct {
	Tag   string         `xml:"TAG"`
	Value *NullableFloat `xml:"VALUE"`
	Units string         `xml:"UNITS"`
}

func (ma *MeasurementAttribute) Equal(compare *MeasurementAttribute) bool {
	if (compare == nil && ma != nil) ||
		(compare != nil && ma == nil) {
		return false
	}
	if compare == nil {
		// Both are nil
		return true
	}

	if compare.Units != ma.Units {
		return false
	}

	if ma.Tag != compare.Tag {
		return false
	}

	return ma.Value.Equal(compare.Value)
}

type CodeAttribute struct {
	Tag   string                      `xml:"TAG"`
	Value *NullableCodeAttributeValue `xml:"VALUE"`
}

func (ca *CodeAttribute) Equal(compare *CodeAttribute) bool {
	if (compare == nil && ca != nil) ||
		(compare != nil && ca == nil) {
		return false
	}
	if compare == nil {
		// Both are nil
		return true
	}
	if ca.Tag != compare.Tag {
		return false
	}

	return ca.Value.Equal(compare.Value)
}

type SetAttribute struct {
	Tag   string              `xml:"TAG"`
	Value *NullableAttributes `xml:"VALUE"`
}

func (sa *SetAttribute) Equal(compare *SetAttribute) bool {
	if (compare == nil && sa != nil) ||
		(compare != nil && sa == nil) {
		return false
	}
	if compare == nil {
		// Both are nil
		return true
	}

	if sa.Tag != compare.Tag {
		return false
	}

	return sa.Value.Equal(compare.Value)
}

type CodeAttributeValue struct {
	Code          string          `xml:"CODE"`
	Scheme        string          `xml:"SCHEME"`
	Meaning       string          `xml:"MEANING"`
	SchemeVersion *NullableString `xml:"SCHEME_VERSION"`
}

func (ca *CodeAttributeValue) Equal(compare *CodeAttributeValue) bool {
	if (compare == nil && ca != nil) ||
		(compare != nil && ca == nil) {
		return false
	}
	if compare == nil {
		// Both are nil
		return true
	}

	if ca.Code != compare.Code {
		return false
	}
	if ca.Scheme != compare.Scheme {
		return false
	}
	if ca.Meaning != compare.Meaning {
		return false
	}

	return ca.SchemeVersion.Equal(compare.SchemeVersion)
}

type CodeAttributes struct {
	CodeAttributes []CodeAttribute `xml:"CODE_ATTRIBUTE"`
}

type NullableString struct {
	Value *string
	Nil   bool
}

func (ns *NullableString) Equal(compare *NullableString) bool {
	if (compare == nil && ns != nil) ||
		(compare != nil && ns == nil) {
		return false
	}
	if compare == nil {
		// Both have nil value
		return true
	}

	if ns.Nil != compare.Nil {
		return false
	}

	if (compare.Value == nil && ns.Value != nil) ||
		(compare.Value != nil && ns.Value == nil) {
		return false
	}
	if compare.Value == nil {
		// Both have nil value
		return true
	}

	return *ns.Value == *compare.Value
}

func (ns *NullableString) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if ns.Nil {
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

	if ns.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*ns.Value, start)
}

func (ns *NullableString) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			ns.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v string
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	ns.Value = &v

	return nil
}

type NullableFloat struct {
	Value *float64
	Nil   bool
}

func (nf *NullableFloat) Equal(compare *NullableFloat) bool {
	if (compare == nil && nf != nil) ||
		(compare != nil && nf == nil) {
		return false
	}
	if compare == nil {
		// Both have nil value
		return true
	}

	if nf.Nil != compare.Nil {
		return false
	}

	if (compare.Value == nil && nf.Value != nil) ||
		(compare.Value != nil && nf.Value == nil) {
		return false
	}
	if compare.Value == nil {
		// Both have nil value
		return true
	}

	return *compare.Value == *nf.Value
}

func (nf *NullableFloat) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if nf.Nil {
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

	if nf.Value == nil {
		return e.EncodeElement(nil, start)
	}

	var s string
	if *nf.Value == 0 {
		s = "0.0"
	} else {
		s = strconv.FormatFloat(*nf.Value, 'g', -1, 64)
	}

	return e.EncodeElement(s, start)
}

func (nf *NullableFloat) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			nf.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v float64
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	nf.Value = &v

	return nil
}

type NullableAttributes struct {
	Value *Attributes
	Nil   bool
}

func (na *NullableAttributes) Get(key string) any {
	if na.Nil || na.Value == nil {
		return nil
	}

	for _, a := range na.Value.StringAttributes {
		if a.Tag == key {
			return a.Value
		}
	}

	for _, a := range na.Value.NumericAttributes {
		if a.Tag == key {
			return a.Value
		}
	}

	for _, a := range na.Value.MeasurementAttributes {
		if a.Tag == key {
			return a.Value
		}
	}

	for _, a := range na.Value.CodeAttributes {
		if a.Tag == key {
			return a.Value
		}
	}

	for _, a := range na.Value.SetAttributes {
		if a.Tag == key {
			return a.Value
		}
	}

	return nil
}

func (na *NullableAttributes) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if na.Nil {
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

	if na.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*na.Value, start)
}

func (na *NullableAttributes) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			na.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v Attributes
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	na.Value = &v

	return nil
}

func (na *NullableAttributes) Equal(compare *NullableAttributes) bool {
	if (compare == nil && na != nil) ||
		(compare != nil && na == nil) {
		return false
	}
	if compare == nil {
		// Both have nil attributes
		return true
	}

	if na.Nil != compare.Nil {
		return false
	}

	if (compare.Value == nil && na.Value != nil) ||
		(compare.Value != nil && na.Value == nil) {
		return false
	}
	if compare.Value == nil {
		// Both have nil attributes
		return true
	}

	return na.Value.Equal(compare.Value)
}

type NullableCodeAttributeValue struct {
	Value *CodeAttributeValue
	Nil   bool
}

func (ncav *NullableCodeAttributeValue) Equal(compare *NullableCodeAttributeValue) bool {
	if (compare == nil && ncav != nil) ||
		(compare != nil && ncav == nil) {
		return false
	}
	if compare == nil {
		// Both are nil
		return true
	}

	if ncav.Nil != compare.Nil {
		return false
	}

	return ncav.Value.Equal(compare.Value)
}

func (ncav *NullableCodeAttributeValue) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if ncav.Nil {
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

	if ncav.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*ncav.Value, start)
}

func (ncav *NullableCodeAttributeValue) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			ncav.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v CodeAttributeValue
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	ncav.Value = &v

	return nil
}

type NullableCodeAttributes struct {
	Value *CodeAttributes
	Nil   bool
}

func (nca *NullableCodeAttributes) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if nca.Nil {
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

	if nca.Value == nil {
		return e.EncodeElement(nil, start)
	}

	return e.EncodeElement(*nca.Value, start)
}

func (nca *NullableCodeAttributes) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, a := range start.Attr {
		// nolint:revive
		if a.Name.Space == "http://www.w3.org/2001/XMLSchema-instance" &&
			a.Name.Local == "nil" &&
			a.Value == "true" {
			nca.Nil = true

			// consume element
			var discard any

			return d.DecodeElement(&discard, &start)
		}
	}

	var v CodeAttributes
	if err := d.DecodeElement(&v, &start); err != nil {
		return err
	}
	nca.Value = &v

	return nil
}
