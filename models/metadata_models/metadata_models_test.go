package metadata_models

import (
	"encoding/xml"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMetadataStandardVersion(t *testing.T) {
	for _, tc := range []struct {
		input         string
		want          MetadataStandardVersion
		wantSupported bool
	}{
		{input: "2.0.0", want: MetadataStandardVersion2, wantSupported: true},
		{input: "2.0.13", want: MetadataStandardVersion2, wantSupported: true},
		{input: "3.0.0", want: MetadataStandardVersion3, wantSupported: true},
		{input: "3.0.1", want: MetadataStandardVersion3, wantSupported: true},
		{input: "1.0.0", want: MetadataStandardVersionUnsupported},
		{input: "2.1.0", want: MetadataStandardVersionUnsupported},
		{input: "3.1.0", want: MetadataStandardVersionUnsupported},
		{input: "4.0.0", want: MetadataStandardVersionUnsupported},
		{input: "3.0", want: MetadataStandardVersionUnsupported},
		{input: " 3.0.0", want: MetadataStandardVersionUnsupported},
		{input: "3.0.0-rc.1", want: MetadataStandardVersionUnsupported},
		{input: "", want: MetadataStandardVersionUnsupported},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got := ParseMetadataStandardVersion(tc.input)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantSupported, got.Supported())
		})
	}
}

const datasetV2XML = `<DATASET_SET>
  <DATASET alias="ds" accession="aa-Dataset-1">
    <TITLE>title</TITLE>
    <SHORT_NAME>short</SHORT_NAME>
    <VERSION>1.0.0</VERSION>
    <METADATA_STANDARD>2.0.0</METADATA_STANDARD>
    <DATASET_TYPE>Whole slide imaging</DATASET_TYPE>
    <IMAGE_REF alias="img" accession="aa-Image-1"/>
    <ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>
  </DATASET>
</DATASET_SET>`

const datasetV3XML = `<DATASET_SET>
  <DATASET alias="ds" accession="aa-Dataset-1">
    <TITLE>title</TITLE>
    <SHORT_NAME>short</SHORT_NAME>
    <DESCRIPTION>description</DESCRIPTION>
    <VERSION>1.0.0</VERSION>
    <METADATA_STANDARD>3.0.0</METADATA_STANDARD>
    <DATASET_TYPE>Whole slide imaging</DATASET_TYPE>
    <BIGPICTURE_NODE>Non-Clinical node</BIGPICTURE_NODE>
    <IMAGE_REF alias="img" accession="aa-Image-1"/>
    <LANDING_PAGE_REF alias="lp" accession="aa-LandingPage-1"/>
    <ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>
  </DATASET>
</DATASET_SET>`

func TestDatasetSetV2AndV3(t *testing.T) {
	t.Run("v2", func(t *testing.T) {
		var ds DatasetSet
		require.NoError(t, xml.Unmarshal([]byte(datasetV2XML), &ds))
		require.Len(t, ds.Dataset, 1)
		assert.Equal(t, MetadataStandardVersion2, ParseMetadataStandardVersion(ds.Dataset[0].MetadataStandard))
		assert.Nil(t, ds.Dataset[0].Description)
		assert.Nil(t, ds.Dataset[0].BigpictureNode)
		assert.Nil(t, ds.Dataset[0].LandingPageRef)
		assert.True(t, ds.Dataset[0].Attributes.Nil)

		out, err := xml.Marshal(&ds)
		require.NoError(t, err)
		assert.NotContains(t, string(out), "BIGPICTURE_NODE")
		assert.NotContains(t, string(out), "LANDING_PAGE_REF")
		assertRoundTrip(t, &ds, out, new(DatasetSet))
	})

	t.Run("v3", func(t *testing.T) {
		var ds DatasetSet
		require.NoError(t, xml.Unmarshal([]byte(datasetV3XML), &ds))
		require.Len(t, ds.Dataset, 1)
		d := ds.Dataset[0]
		assert.Equal(t, MetadataStandardVersion3, ParseMetadataStandardVersion(d.MetadataStandard))
		require.NotNil(t, d.Description)
		assert.Equal(t, "description", *d.Description)
		require.NotNil(t, d.BigpictureNode)
		assert.Equal(t, BigpictureNodeNonClinical, *d.BigpictureNode)
		require.NotNil(t, d.LandingPageRef)
		assert.Equal(t, "aa-LandingPage-1", d.LandingPageRef.Accession)

		out, err := xml.Marshal(&ds)
		require.NoError(t, err)
		// Element order must follow the xsd sequence
		assert.Contains(t, string(out), "<DATASET_TYPE>Whole slide imaging</DATASET_TYPE><BIGPICTURE_NODE>Non-Clinical node</BIGPICTURE_NODE><IMAGE_REF")
		assert.Contains(t, string(out), `</IMAGE_REF><LANDING_PAGE_REF alias="lp" accession="aa-LandingPage-1"></LANDING_PAGE_REF><ATTRIBUTES`)
		assertRoundTrip(t, &ds, out, new(DatasetSet))
	})
}

func TestImageFileChecksums(t *testing.T) {
	const v2 = `<IMAGE_SET><IMAGE alias="img"><IMAGE_OF alias="slide"/><IMAGE_TYPE><WSI_IMAGE/></IMAGE_TYPE><FILES>` +
		`<FILE filename="a.dcm" filetype="dcm" checksum_method="SHA256" checksum="enc"/>` +
		`</FILES><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></IMAGE></IMAGE_SET>`
	const v3 = `<IMAGE_SET><IMAGE alias="img"><IMAGE_OF alias="slide"/><IMAGE_TYPE><WSI_IMAGE/></IMAGE_TYPE><FILES>` +
		`<FILE filename="a.dcm" filetype="dcm" checksum_method="SHA256" unencrypted_checksum="unenc"/>` +
		`</FILES><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></IMAGE></IMAGE_SET>`

	var v2Set ImageSet
	require.NoError(t, xml.Unmarshal([]byte(v2), &v2Set))
	assert.Equal(t, "enc", v2Set.Images[0].Files.Files[0].Checksum)
	assert.Empty(t, v2Set.Images[0].Files.Files[0].UnencryptedChecksum)
	out, err := xml.Marshal(&v2Set)
	require.NoError(t, err)
	assert.Contains(t, string(out), ` checksum="enc"`)
	assert.NotContains(t, string(out), "unencrypted_checksum")

	var v3Set ImageSet
	require.NoError(t, xml.Unmarshal([]byte(v3), &v3Set))
	assert.Empty(t, v3Set.Images[0].Files.Files[0].Checksum)
	assert.Equal(t, "unenc", v3Set.Images[0].Files.Files[0].UnencryptedChecksum)
	out, err = xml.Marshal(&v3Set)
	require.NoError(t, err)
	assert.NotContains(t, string(out), ` checksum="`)
	assert.Contains(t, string(out), ` unencrypted_checksum="unenc"`)
}

func TestObserverSetV2AndV3(t *testing.T) {
	const v2 = `<OBSERVER_SET><OBSERVER alias="obs"><OBSERVER_TYPE>Human</OBSERVER_TYPE>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></OBSERVER></OBSERVER_SET>`
	const v3 = `<OBSERVER_SET><OBSERVER alias="obs">` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></OBSERVER></OBSERVER_SET>`

	var v2Set ObserverSet
	require.NoError(t, xml.Unmarshal([]byte(v2), &v2Set))
	require.NotNil(t, v2Set.Observers[0].ObserverType)
	assert.Equal(t, "Human", *v2Set.Observers[0].ObserverType)
	out, err := xml.Marshal(&v2Set)
	require.NoError(t, err)
	assertRoundTrip(t, &v2Set, out, new(ObserverSet))

	var v3Set ObserverSet
	require.NoError(t, xml.Unmarshal([]byte(v3), &v3Set))
	assert.Nil(t, v3Set.Observers[0].ObserverType)
	out, err = xml.Marshal(&v3Set)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "OBSERVER_TYPE")
}

func TestAnnotationSetV2AndV3(t *testing.T) {
	const v2 = `<ANNOTATION_SET><ANNOTATION alias="ann"><IMAGE_REF alias="img"/><FILES>` +
		`<FILE filename="a.json" filetype="json" checksum_method="SHA256" checksum="enc"/></FILES>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION></ANNOTATION_SET>`
	const v3 = `<ANNOTATION_SET><ANNOTATION alias="ann"><IMAGE_REF alias="img"/><FILES>` +
		`<FILE filename="a.geojson" filetype="geojson" checksum_method="SHA256" unencrypted_checksum="unenc"/></FILES>` +
		`<ANNOTATOR_REF alias="annotator1"/><ANNOTATOR_REF alias="annotator2"/>` +
		`<ONTOLOGY_REF alias="ontology"/><TASK_REF alias="task"/>` +
		`<PARENT_ANNOTATION_REF xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION></ANNOTATION_SET>`

	var v2Set AnnotationSet
	require.NoError(t, xml.Unmarshal([]byte(v2), &v2Set))
	a := v2Set.Annotation[0]
	assert.Equal(t, "json", a.Files.Files[0].FileType)
	assert.Empty(t, a.AnnotatorRef)
	assert.Nil(t, a.OntologyRef)
	assert.Nil(t, a.TaskRef)
	assert.Nil(t, a.ParentAnnotationRef)
	out, err := xml.Marshal(&v2Set)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "ANNOTATOR_REF")
	assert.NotContains(t, string(out), "PARENT_ANNOTATION_REF")
	assertRoundTrip(t, &v2Set, out, new(AnnotationSet))

	var v3Set AnnotationSet
	require.NoError(t, xml.Unmarshal([]byte(v3), &v3Set))
	a = v3Set.Annotation[0]
	assert.Equal(t, "geojson", a.Files.Files[0].FileType)
	require.Len(t, a.AnnotatorRef, 2)
	assert.Equal(t, "annotator2", a.AnnotatorRef[1].Alias)
	require.NotNil(t, a.OntologyRef)
	assert.Equal(t, "ontology", a.OntologyRef.Alias)
	require.NotNil(t, a.TaskRef)
	assert.Equal(t, "task", a.TaskRef.Alias)
	require.NotNil(t, a.ParentAnnotationRef)
	assert.True(t, a.ParentAnnotationRef.Nil)
	out, err = xml.Marshal(&v3Set)
	require.NoError(t, err)
	assert.Contains(t, string(out), `</FILES><ANNOTATOR_REF alias="annotator1"></ANNOTATOR_REF><ANNOTATOR_REF alias="annotator2"></ANNOTATOR_REF><ONTOLOGY_REF alias="ontology"></ONTOLOGY_REF><TASK_REF alias="task"></TASK_REF><PARENT_ANNOTATION_REF`)
	assertRoundTrip(t, &v3Set, out, new(AnnotationSet))

	// Non nil parent annotation ref
	const v3Parent = `<ANNOTATION_SET><ANNOTATION alias="ann"><IMAGE_REF alias="img"/><FILES/>` +
		`<PARENT_ANNOTATION_REF alias="parent" accession="aa-Annotation-1"/>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION></ANNOTATION_SET>`
	var parentSet AnnotationSet
	require.NoError(t, xml.Unmarshal([]byte(v3Parent), &parentSet))
	require.NotNil(t, parentSet.Annotation[0].ParentAnnotationRef)
	require.NotNil(t, parentSet.Annotation[0].ParentAnnotationRef.Value)
	assert.Equal(t, "aa-Annotation-1", parentSet.Annotation[0].ParentAnnotationRef.Value.Accession)
	out, err = xml.Marshal(&parentSet)
	require.NoError(t, err)
	assert.Contains(t, string(out), `<PARENT_ANNOTATION_REF alias="parent" accession="aa-Annotation-1"></PARENT_ANNOTATION_REF>`)
}

func TestObservationV2AnnotationRef(t *testing.T) {
	const v2 = `<OBSERVATION_SET><OBSERVATION alias="obs"><ANNOTATION_REF alias="ann"/>` +
		`<STATEMENT><STATEMENT_TYPE>Diagnosis</STATEMENT_TYPE><STATEMENT_STATUS>Final</STATEMENT_STATUS></STATEMENT>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></OBSERVATION></OBSERVATION_SET>`

	var set ObservationSet
	require.NoError(t, xml.Unmarshal([]byte(v2), &set))
	require.NotNil(t, set.Observations[0].AnnotationRef)
	assert.Equal(t, "ann", set.Observations[0].AnnotationRef.Alias)
}

func TestAnnotatorSet(t *testing.T) {
	const v3 = `<ANNOTATOR_SET><ANNOTATOR alias="annotator" accession="aa-Annotator-1">` +
		`<ATTRIBUTES><STRING_ATTRIBUTE><TAG>type</TAG><VALUE>Human</VALUE></STRING_ATTRIBUTE></ATTRIBUTES>` +
		`</ANNOTATOR></ANNOTATOR_SET>`

	var set AnnotatorSet
	require.NoError(t, xml.Unmarshal([]byte(v3), &set))
	require.Len(t, set.Annotators, 1)
	assert.Equal(t, "aa-Annotator-1", set.Annotators[0].Accession)
	value, ok := set.Annotators[0].Attributes.Get("type").(*NullableString)
	require.True(t, ok)
	assert.Equal(t, "Human", *value.Value)
	assert.Equal(t, MetadataFileTypeAnnotator, set.MetadataFileType())

	out, err := xml.Marshal(&set)
	require.NoError(t, err)
	assertRoundTrip(t, &set, out, new(AnnotatorSet))
}

func TestOntologySet(t *testing.T) {
	const v3 = `<ONTOLOGY_SET><ONTOLOGY alias="ontology"><FILES>` +
		`<FILE filename="ontology.json" filetype="json" checksum_method="SHA256" unencrypted_checksum="unenc"/>` +
		`</FILES><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ONTOLOGY></ONTOLOGY_SET>`

	var set OntologySet
	require.NoError(t, xml.Unmarshal([]byte(v3), &set))
	require.Len(t, set.Ontologies, 1)
	assert.Equal(t, "ontology.json", set.Ontologies[0].Files.File.Filename)
	assert.Equal(t, "json", set.Ontologies[0].Files.File.FileType)
	assert.Equal(t, MetadataFileTypeOntology, set.MetadataFileType())

	out, err := xml.Marshal(&set)
	require.NoError(t, err)
	assertRoundTrip(t, &set, out, new(OntologySet))
}

func TestAnnotationTaskSet(t *testing.T) {
	const v3 = `<ANNOTATION_TASK_SET>` +
		`<ANNOTATION_TASK alias="task1"><FILES>` +
		`<FILE filename="task.pdf" filetype="pdf" checksum_method="SHA256" unencrypted_checksum="unenc"/>` +
		`<FILE filename="task.md" filetype="md" checksum_method="SHA256" unencrypted_checksum="unenc"/>` +
		`</FILES><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION_TASK>` +
		`<ANNOTATION_TASK alias="task2"><FILES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION_TASK>` +
		`</ANNOTATION_TASK_SET>`

	var set AnnotationTaskSet
	require.NoError(t, xml.Unmarshal([]byte(v3), &set))
	require.Len(t, set.AnnotationTasks, 2)
	require.NotNil(t, set.AnnotationTasks[0].Files)
	require.NotNil(t, set.AnnotationTasks[0].Files.Value)
	assert.Len(t, set.AnnotationTasks[0].Files.Value.Files, 2)
	assert.Equal(t, "md", set.AnnotationTasks[0].Files.Value.Files[1].FileType)
	require.NotNil(t, set.AnnotationTasks[1].Files)
	assert.True(t, set.AnnotationTasks[1].Files.Nil)
	assert.Equal(t, MetadataFileTypeAnnotationTask, set.MetadataFileType())

	out, err := xml.Marshal(&set)
	require.NoError(t, err)
	assertRoundTrip(t, &set, out, new(AnnotationTaskSet))
}

func TestMetadataFileTypeStringParse(t *testing.T) {
	for _, mft := range []MetadataFileType{
		MetadataFileTypeDataset,
		MetadataFileTypeImage,
		MetadataFileTypeAnnotation,
		MetadataFileTypeObservation,
		MetadataFileTypeObserver,
		MetadataFileTypePolicy,
		MetadataFileTypeRems,
		MetadataFileTypeSample,
		MetadataFileTypeStaining,
		MetadataFileTypeAnnotator,
		MetadataFileTypeOntology,
		MetadataFileTypeAnnotationTask,
	} {
		assert.Equal(t, mft, ParseMetadataFileType(mft.String()))
	}
}

// assertRoundTrip unmarshals marshaled into target and asserts it equals original
func assertRoundTrip[T any](t *testing.T, original T, marshaled []byte, target T) {
	t.Helper()

	require.NoError(t, xml.Unmarshal(marshaled, target))
	assert.Equal(t, original, target)
}

func TestAttributesEqual(t *testing.T) {
	str := func(tag, value string) StringAttribute {
		return StringAttribute{Tag: tag, Value: &NullableString{Value: &value}}
	}
	nilStr := func(tag string) StringAttribute {
		return StringAttribute{Tag: tag, Value: &NullableString{Nil: true}}
	}

	for _, tc := range []struct {
		name string
		a, b *Attributes
		want bool
	}{
		{name: "both_nil", a: nil, b: nil, want: true},
		{name: "one_nil", a: &Attributes{}, b: nil, want: false},
		{name: "both_empty", a: &Attributes{}, b: &Attributes{}, want: true},
		{
			name: "same_order",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("b", "2")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("b", "2")}},
			want: true,
		}, {
			name: "different_order",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("b", "2")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("b", "2"), str("a", "1")}},
			want: true,
		}, {
			name: "duplicate_tags_different_order",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("a", "2"), str("b", "3")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("b", "3"), str("a", "2"), str("a", "1")}},
			want: true,
		}, {
			name: "duplicate_tags_different_values",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("a", "1")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("a", "2")}},
			want: false,
		}, {
			name: "different_value",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("a", "2")}},
			want: false,
		}, {
			name: "nil_vs_empty_value",
			a:    &Attributes{StringAttributes: []StringAttribute{nilStr("a")}},
			b:    &Attributes{StringAttributes: []StringAttribute{{Tag: "a", Value: &NullableString{}}}},
			want: false,
		}, {
			name: "different_lengths",
			a:    &Attributes{StringAttributes: []StringAttribute{str("a", "1")}},
			b:    &Attributes{StringAttributes: []StringAttribute{str("a", "1"), str("b", "2")}},
			want: false,
		}, {
			name: "nested_set_attributes_different_order",
			a: &Attributes{SetAttributes: []SetAttribute{{Tag: "set", Value: &NullableAttributes{Value: &Attributes{
				StringAttributes: []StringAttribute{str("a", "1"), str("b", "2")},
			}}}}},
			b: &Attributes{SetAttributes: []SetAttribute{{Tag: "set", Value: &NullableAttributes{Value: &Attributes{
				StringAttributes: []StringAttribute{str("b", "2"), str("a", "1")},
			}}}}},
			want: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var aBefore, bBefore []StringAttribute
			if tc.a != nil {
				aBefore = slices.Clone(tc.a.StringAttributes)
			}
			if tc.b != nil {
				bBefore = slices.Clone(tc.b.StringAttributes)
			}

			assert.Equal(t, tc.want, tc.a.Equal(tc.b))
			assert.Equal(t, tc.want, tc.b.Equal(tc.a))

			// Equal should not modify the order of the attributes
			if tc.a != nil {
				assert.Equal(t, aBefore, tc.a.StringAttributes)
			}
			if tc.b != nil {
				assert.Equal(t, bBefore, tc.b.StringAttributes)
			}
		})
	}
}

func TestNullableEqualComparesNil(t *testing.T) {
	assert.False(t, (&NullableString{Nil: true}).Equal(&NullableString{}))
	assert.True(t, (&NullableString{Nil: true}).Equal(&NullableString{Nil: true}))
	assert.False(t, (&NullableFloat{Nil: true}).Equal(&NullableFloat{}))
	assert.True(t, (&NullableFloat{Nil: true}).Equal(&NullableFloat{Nil: true}))
	assert.False(t, (&NullableAttributes{Nil: true}).Equal(&NullableAttributes{}))
	assert.True(t, (&NullableAttributes{Nil: true}).Equal(&NullableAttributes{Nil: true}))
	assert.False(t, (&NullableCodeAttributeValue{Nil: true}).Equal(&NullableCodeAttributeValue{}))
	assert.True(t, (&NullableCodeAttributeValue{Nil: true}).Equal(&NullableCodeAttributeValue{Nil: true}))

	value := &CodeAttributeValue{Code: "1", Scheme: "s", Meaning: "m"}
	assert.True(t, (&NullableCodeAttributeValue{Value: value}).Equal(&NullableCodeAttributeValue{Value: value}))
	assert.False(t, (&NullableCodeAttributeValue{Value: value}).Equal(&NullableCodeAttributeValue{Value: &CodeAttributeValue{Code: "2"}}))
}
