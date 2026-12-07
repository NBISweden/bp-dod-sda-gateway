package dataset_on_demand_service

import (
	"context"
	"encoding/xml"
	"testing"

	"github.com/NBISweden/bp-dod-sda-gateway/models"
	"github.com/NBISweden/bp-dod-sda-gateway/models/metadata_models"
	"github.com/stretchr/testify/assert"
)

func TestBuildOnDemandDataset(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		originDatasets       map[string]*models.OriginDataset
		imageAccessions      map[string]map[string]struct{}
		wantImageCount       int
		wantObservationCount int
	}{
		{
			name: "2_images_different_origin_datasets",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDataset("dataset1"),
				"dataset2": generateTestOriginDataset("dataset2"),
				"dataset3": generateTestOriginDataset("dataset3"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
				}, "dataset2": {
					"dataset2_image_1_accession": {},
				},
			},
		}, {
			name: "3_images_different_origin_datasets",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDataset("dataset1"),
				"dataset2": generateTestOriginDataset("dataset2"),
				"dataset3": generateTestOriginDataset("dataset3"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
				}, "dataset2": {
					"dataset2_image_2_accession": {},
				}, "dataset3": {
					"dataset3_image_3_accession": {},
				},
			},
		}, {
			name: "3_images_same_origin_dataset",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDataset("dataset1"),
				"dataset2": generateTestOriginDataset("dataset2"),
				"dataset3": generateTestOriginDataset("dataset3"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
					"dataset1_image_2_accession": {},
					"dataset1_image_3_accession": {},
				},
			},
		}, {
			name: "mixed_v2_v3_origin_datasets",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDataset("dataset1"),
				"dataset2": generateTestOriginDatasetV3("dataset2"),
				"dataset3": generateTestOriginDatasetV3("dataset3"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
				}, "dataset2": {
					"dataset2_image_1_accession": {},
					"dataset2_image_2_accession": {},
				}, "dataset3": {
					"dataset3_image_3_accession": {},
				},
			},
		}, {
			name: "1_image_v3",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDatasetV3("dataset1"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
				},
			},
		}, {
			name: "1_image",
			originDatasets: map[string]*models.OriginDataset{
				"dataset1": generateTestOriginDataset("dataset1"),
				"dataset2": generateTestOriginDataset("dataset2"),
				"dataset3": generateTestOriginDataset("dataset3"),
			},
			imageAccessions: map[string]map[string]struct{}{
				"dataset1": {
					"dataset1_image_1_accession": {},
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onDemandDataset := buildOnDemandDataset(context.Background(), tc.originDatasets, tc.imageAccessions)

			if len(onDemandDataset.DatasetMetadata.MetadataSet.Dataset) != 1 {
				t.Error("OnDemandDataset dataset metadata not 1")
				t.FailNow()
			}
			var expectedImageCount int
			for _, imageAccessions := range tc.imageAccessions {
				for imageAccession := range imageAccessions {
					expectedImageCount++
					var found bool

					for _, imageRef := range onDemandDataset.DatasetMetadata.MetadataSet.Dataset[0].ImageRef {
						if imageAccession != imageRef.Accession {
							continue
						}
						found = true

						assert.Equal(t, imageRef.Alias, imageRef.Accession)

						var slideAccession string

						for _, image := range onDemandDataset.ImageMetadata.MetadataSet.Images {
							if imageRef.Accession != image.Accession {
								continue
							}
							assert.Equal(t, image.Alias, image.Accession)
							assert.Equal(t, image.ImageOf.Alias, image.ImageOf.Accession)
							slideAccession = image.ImageOf.Accession

							break
						}
						if slideAccession == "" {
							t.Errorf("OnDemandDataset image metadata does not contain an expected slide reference for image with accession: %s", imageAccession)
							t.Fail()

							break
						}

						var blockAccession string
						var stainingAccession string

						for _, slide := range onDemandDataset.SampleMetadata.MetadataSet.Slides {
							if slide.Accession != slideAccession {
								continue
							}
							assert.Equal(t, slide.Alias, slide.Accession)
							assert.Equal(t, slide.CreatedFromRef.Alias, slide.CreatedFromRef.Accession)
							assert.Equal(t, slide.StainingInformationRef.Alias, slide.StainingInformationRef.Accession)

							blockAccession = slide.CreatedFromRef.Accession
							stainingAccession = slide.StainingInformationRef.Accession

							break
						}

						if stainingAccession == "" {
							t.Errorf("OnDemandDataset sample metadata does not contain an expected stainging for slide with accession: %s", slideAccession)
							t.Fail()

							break
						}

						if blockAccession == "" {
							t.Errorf("OnDemandDataset sample metadata does not contain an expected block for slide with accession: %s", slideAccession)
							t.Fail()

							break
						}

						var stainingFound bool
						for _, staining := range onDemandDataset.StainingMetadata.MetadataSet.Staining {
							if staining.Accession != stainingAccession {
								continue
							}
							assert.Equal(t, staining.Alias, staining.Accession)
							stainingFound = true

							break
						}
						if !stainingFound {
							t.Errorf("OnDemandDataset staining metadata does not contain an expected staining with accession: %s", stainingAccession)
							t.Fail()

							break
						}

						var specimenRefs []string
						for _, block := range onDemandDataset.SampleMetadata.MetadataSet.Blocks {
							if block.Accession != blockAccession {
								continue
							}
							assert.Equal(t, block.Alias, block.Accession)
							for _, sampledRef := range block.SampledFromRef {
								assert.Equal(t, sampledRef.Alias, sampledRef.Accession)
								specimenRefs = append(specimenRefs, sampledRef.Accession)
							}

							break
						}

						if len(specimenRefs) == 0 {
							t.Errorf("OnDemandDataset sample metadata does not contain any expected specimen refs with block accession: %s", blockAccession)
							t.Fail()

							break
						}

						var biologicalBeingRefs []string
						var caseRefs []string
						for _, specimenRef := range specimenRefs {
							var specimenFound bool

							for _, specimen := range onDemandDataset.SampleMetadata.MetadataSet.Specimens {
								if specimenRef != specimen.Accession {
									continue
								}
								specimenFound = true
								assert.Equal(t, specimen.Alias, specimen.Accession)
								assert.Equal(t, specimen.ExtractedFromRef.Alias, specimen.ExtractedFromRef.Accession)
								biologicalBeingRefs = append(biologicalBeingRefs, specimen.ExtractedFromRef.Accession)

								if specimen.PartOfCaseRef != nil {
									assert.Equal(t, specimen.PartOfCaseRef.Alias, specimen.PartOfCaseRef.Accession)
									caseRefs = append(caseRefs, specimen.PartOfCaseRef.Accession)
								}

								break
							}

							if !specimenFound {
								t.Errorf("OnDemandDataset sample metadata does not contain expected specimen with accession: %s", specimenRef)
								t.Fail()
							}
						}

						for _, biologicalBeingRef := range biologicalBeingRefs {
							var biologicalBeingFound bool

							for _, biologicalBeing := range onDemandDataset.SampleMetadata.MetadataSet.BiologicalBeings {
								if biologicalBeingRef != biologicalBeing.Accession {
									continue
								}
								biologicalBeingFound = true
								assert.Equal(t, biologicalBeing.Alias, biologicalBeing.Accession)

								break
							}

							if !biologicalBeingFound {
								t.Errorf("OnDemandDataset sample metadata does not contain expected biological being with accession: %s", biologicalBeingRef)
								t.Fail()
							}
						}

						for _, caseRef := range caseRefs {
							var caseFound bool

							for _, caseEntity := range onDemandDataset.SampleMetadata.MetadataSet.Cases {
								if caseRef != caseEntity.Accession {
									continue
								}
								caseFound = true
								assert.Equal(t, caseEntity.Alias, caseEntity.Accession)

								break
							}

							if !caseFound {
								t.Errorf("OnDemandDataset sample metadata does not contain expected case with accession: %s", caseRef)
								t.Fail()
							}
						}

						break
					}

					if !found {
						t.Errorf("OnDemandDataset dataset metadata does not contain expected image accession ref: %s", imageAccession)
						t.Fail()
					}
				}
			}

			assert.Equal(t, len(onDemandDataset.DatasetMetadata.MetadataSet.Dataset[0].ImageRef), expectedImageCount)
			assert.Equal(t, len(onDemandDataset.ImageMetadata.MetadataSet.Images), expectedImageCount)

			assertMetadataStandardV3(t, onDemandDataset)
		})
	}
}

// assertMetadataStandardV3 asserts that the on demand dataset fulfills the metadata standard v3.0.0 requirements that differ from v2.0.0
func assertMetadataStandardV3(t *testing.T, onDemandDataset *models.OnDemandDataset) {
	t.Helper()

	dataset := onDemandDataset.DatasetMetadata.MetadataSet.Dataset[0]
	assert.Equal(t, "3.0.0", dataset.MetadataStandard)
	assert.Equal(t, metadata_models.MetadataStandardVersion3, metadata_models.ParseMetadataStandardVersion(dataset.MetadataStandard))
	if assert.NotNil(t, dataset.Description) {
		assert.Equal(t, "On Demand Dataset", *dataset.Description)
	}
	if assert.NotNil(t, dataset.BigpictureNode) {
		assert.Equal(t, metadata_models.BigpictureNodeOther, *dataset.BigpictureNode)
	}
	assert.Empty(t, dataset.AnnotationRef)
	assert.Nil(t, dataset.LandingPageRef)

	for _, image := range onDemandDataset.ImageMetadata.MetadataSet.Images {
		for _, file := range image.Files.Files {
			assert.Empty(t, file.Checksum, "encrypted checksum should not be included in on demand dataset")
			assert.NotEmpty(t, file.UnencryptedChecksum)
		}
	}

	for _, observation := range onDemandDataset.ObservationMetadata.MetadataSet.Observations {
		assert.Nil(t, observation.AnnotationRef)
	}

	if onDemandDataset.ObserverMetadata != nil {
		for _, observer := range onDemandDataset.ObserverMetadata.MetadataSet.Observers {
			assert.Nil(t, observer.ObserverType)
		}
	}

	datasetXML, err := xml.Marshal(onDemandDataset.DatasetMetadata.MetadataSet)
	assert.NoError(t, err)
	assert.Contains(t, string(datasetXML), "<DESCRIPTION>On Demand Dataset</DESCRIPTION>")
	assert.Contains(t, string(datasetXML), "<METADATA_STANDARD>3.0.0</METADATA_STANDARD><DATASET_TYPE>Whole slide imaging</DATASET_TYPE><BIGPICTURE_NODE>Other</BIGPICTURE_NODE>")
	assert.NotContains(t, string(datasetXML), "LANDING_PAGE_REF")

	imageXML, err := xml.Marshal(onDemandDataset.ImageMetadata.MetadataSet)
	assert.NoError(t, err)
	assert.NotContains(t, string(imageXML), ` checksum="`)
	assert.Contains(t, string(imageXML), ` unencrypted_checksum="`)

	if onDemandDataset.ObserverMetadata != nil {
		observerXML, err := xml.Marshal(onDemandDataset.ObserverMetadata.MetadataSet)
		assert.NoError(t, err)
		assert.NotContains(t, string(observerXML), "OBSERVER_TYPE")
	}
}

// generateTestOriginDatasetV3 generates a test origin dataset following metadata standard v3.0.0
func generateTestOriginDatasetV3(datasetName string) *models.OriginDataset {
	originDataset := generateTestOriginDataset(datasetName)

	originDataset.Dataset.Dataset[0].MetadataStandard = "3.0.0"
	originDataset.Dataset.Dataset[0].Description = new(datasetName + " description")
	originDataset.Dataset.Dataset[0].BigpictureNode = new(metadata_models.BigpictureNodeNonClinical)
	originDataset.Dataset.Dataset[0].LandingPageRef = &metadata_models.Reference{
		Alias:     datasetName + "_landing_page_alias",
		Accession: datasetName + "_landing_page_accession",
	}
	for i := range originDataset.Observer.Observers {
		originDataset.Observer.Observers[i].ObserverType = nil
	}

	return originDataset
}

const (
	testEncryptedChecksum   = "0e5751c026e543b2e8ab2eb06099daa1d1e5df47778f7787faab45cdf12fe3a8"
	testUnencryptedChecksum = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
)

func generateTestOriginDataset(datasetName string) *models.OriginDataset {
	attributes := metadata_models.NullableAttributes{
		Value: &metadata_models.Attributes{
			StringAttributes: []metadata_models.StringAttribute{
				{
					Tag: "string_attr_1",
					Value: &metadata_models.NullableString{
						Value: new("value_1"),
						Nil:   false,
					},
				}, {
					Tag: "string_attr_2",
					Value: &metadata_models.NullableString{
						Value: new("value_2"),
						Nil:   false,
					},
				}, {
					Tag: "string_attr_3",
					Value: &metadata_models.NullableString{
						Value: nil,
						Nil:   true,
					},
				},
			},
			NumericAttributes: []metadata_models.NumericAttribute{
				{
					Tag: "numeric_attr_1",
					Value: &metadata_models.NullableFloat{
						Value: new(1.1),
						Nil:   false,
					},
				}, {
					Tag: "numeric_attr_2",
					Value: &metadata_models.NullableFloat{
						Value: nil,
						Nil:   true,
					},
				},
			},
			MeasurementAttributes: []metadata_models.MeasurementAttribute{
				{
					Tag: "measurement_attr_1",
					Value: &metadata_models.NullableFloat{
						Value: new(2.2),
						Nil:   false,
					},
					Units: "test_unit",
				},
			},
			CodeAttributes: []metadata_models.CodeAttribute{
				{
					Tag: "code_attr_1",
					Value: &metadata_models.NullableCodeAttributeValue{
						Value: &metadata_models.CodeAttributeValue{
							Code:    "123",
							Scheme:  "test",
							Meaning: "unit_test",
							SchemeVersion: &metadata_models.NullableString{
								Value: new("unit_test"),
								Nil:   false,
							},
						},
						Nil: false,
					},
				},
			},
			SetAttributes: []metadata_models.SetAttribute{
				{
					Tag: "set_attr_1",
					Value: &metadata_models.NullableAttributes{
						Value: &metadata_models.Attributes{
							StringAttributes: []metadata_models.StringAttribute{
								{
									Tag: "set_attr_1/string_attr_1",
									Value: &metadata_models.NullableString{
										Value: nil,
										Nil:   true,
									},
								},
							},
						},
						Nil: false,
					},
				},
			},
		},
		Nil: false,
	}

	return &models.OriginDataset{
		Accession:          "dataset1",
		RemsWorkflowID:     2,
		RemsOrganisationID: "test-org",
		Dataset: &metadata_models.DatasetSet{
			Dataset: []metadata_models.Dataset{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_alias",
						Accession: datasetName + "_accession",
					},
					Title:                    datasetName,
					ShortName:                datasetName,
					Description:              nil,
					Version:                  "1.0.0",
					MetadataStandard:         "2.0.0",
					DatasetOwnerContactEmail: nil,
					DatasetType:              nil,
					ImageRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_image_1_alias",
							Accession: datasetName + "_image_1_accession",
						}, {
							Alias:     datasetName + "_image_2_alias",
							Accession: datasetName + "_image_2_accession",
						}, {
							Alias:     datasetName + "_image_3_alias",
							Accession: datasetName + "_image_3_accession",
						},
					},
					ObservationRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observation_1_alias",
							Accession: datasetName + "_observation_1_accession",
						}, {
							Alias:     datasetName + "_observation_2_alias",
							Accession: datasetName + "_observation_2_accession",
						}, {
							Alias:     datasetName + "_observation_3_alias",
							Accession: datasetName + "_observation_3_accession",
						}, {
							Alias:     datasetName + "_observation_4_alias",
							Accession: datasetName + "_observation_4_accession",
						}, {
							Alias:     datasetName + "_observation_5_alias",
							Accession: datasetName + "_observation_5_accession",
						}, {
							Alias:     datasetName + "_observation_6_alias",
							Accession: datasetName + "_observation_6_accession",
						}, {
							Alias:     datasetName + "_observation_7_alias",
							Accession: datasetName + "_observation_7_accession",
						},
					},
					ComplementsDatasetRef: nil,
					Attributes:            &attributes,
				},
			},
		},
		Image: &metadata_models.ImageSet{
			Images: []metadata_models.Image{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_image_1_alias",
						Accession: datasetName + "_image_1_accession",
					},
					ImageOf: metadata_models.Reference{
						Alias:     datasetName + "_slide_1_alias",
						Accession: datasetName + "_slide_1_accession",
					},
					ImageType: metadata_models.ImageTypeChoice{
						WSIImage: new(""),
					},
					Files: metadata_models.ImageFiles{
						Files: []metadata_models.ImageFile{
							{
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_1/file_1",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							}, {
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_1/file_2",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							},
						},
					},
					Attributes: attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_image_2_alias",
						Accession: datasetName + "_image_2_accession",
					},
					ImageOf: metadata_models.Reference{
						Alias:     datasetName + "_slide_2_alias",
						Accession: datasetName + "_slide_2_accession",
					},
					ImageType: metadata_models.ImageTypeChoice{
						WSIImage: new(""),
					},
					Files: metadata_models.ImageFiles{
						Files: []metadata_models.ImageFile{
							{
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_2/file_1",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							}, {
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_2/file_2",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							},
						},
					},
					Attributes: attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_image_3_alias",
						Accession: datasetName + "_image_3_accession",
					},
					ImageOf: metadata_models.Reference{
						Alias:     datasetName + "_slide_2_alias",
						Accession: datasetName + "_slide_2_accession",
					},
					ImageType: metadata_models.ImageTypeChoice{
						WSIImage: new(""),
					},
					Files: metadata_models.ImageFiles{
						Files: []metadata_models.ImageFile{
							{
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_3/file_1",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							}, {
								FileBaseType: metadata_models.FileBaseType{
									Filename:            datasetName + "/image_3/file_2",
									ChecksumMethod:      "SHA256",
									Checksum:            testEncryptedChecksum,
									UnencryptedChecksum: testUnencryptedChecksum,
								},
								FileType: "dcm",
							},
						},
					},
					Attributes: attributes,
				},
			},
		},
		Annotation: nil,
		Observation: &metadata_models.ObservationSet{
			Observations: []metadata_models.Observation{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_1_alias",
						Accession: datasetName + "_observation_1_accession",
					},
					ImageRef: &metadata_models.Reference{
						Alias:     datasetName + "_image_1_alias",
						Accession: datasetName + "_image_1_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_1_alias",
							Accession: datasetName + "_observer_1_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Diagnosis",
						StatementStatus: "Summary",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Value: new("test observation"),
							Nil:   false,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_2_alias",
						Accession: datasetName + "_observation_2_accession",
					},
					BlockRef: &metadata_models.Reference{
						Alias:     datasetName + "_block_1_alias",
						Accession: datasetName + "_block_1_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_1_alias",
							Accession: datasetName + "_observer_1_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Diagnosis",
						StatementStatus: "Summary",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Value: new("test observer observation"),
							Nil:   false,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_3_alias",
						Accession: datasetName + "_observation_3_accession",
					},
					SpecimenRef: &metadata_models.Reference{
						Alias:     datasetName + "_specimen_1_alias",
						Accession: datasetName + "_specimen_1_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_1_alias",
							Accession: datasetName + "_observer_1_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Diagnosis",
						StatementStatus: "Summary",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Value: new("test specimen observation"),
							Nil:   false,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_4_alias",
						Accession: datasetName + "_observation_4_accession",
					},
					SpecimenRef: &metadata_models.Reference{
						Alias:     datasetName + "_slide_2_alias",
						Accession: datasetName + "_slide_2_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_1_alias",
							Accession: datasetName + "_observer_1_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Diagnosis",
						StatementStatus: "Summary",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Value: new("test specimen observation"),
							Nil:   false,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_5_alias",
						Accession: datasetName + "_observation_5_accession",
					},
					ImageRef: &metadata_models.Reference{
						Alias:     datasetName + "_specimen_3_alias",
						Accession: datasetName + "_specimen_3_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_2_alias",
							Accession: datasetName + "_observer_2_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Diagnosis",
						StatementStatus: "Summary",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Value: new("test image observation"),
							Nil:   false,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_6_alias",
						Accession: datasetName + "_observation_6_accession",
					},
					BiologicalBeingRef: &metadata_models.Reference{
						Alias:     datasetName + "_biological_being_1_alias",
						Accession: datasetName + "_biological_being_1_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_2_alias",
							Accession: datasetName + "_observer_2_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Finding",
						StatementStatus: "Distinct",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Nil: true,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observation_7_alias",
						Accession: datasetName + "_observation_7_accession",
					},
					CaseRef: &metadata_models.Reference{
						Alias:     datasetName + "_case_1_alias",
						Accession: datasetName + "_case_1_accession",
					},
					ObserverRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_observer_2_alias",
							Accession: datasetName + "_observer_2_accession",
						},
					},
					Statement: metadata_models.Statement{
						StatementType:   "Finding",
						StatementStatus: "Distinct",
						CodeAttributes: &metadata_models.NullableCodeAttributes{
							Nil: true,
						},
						CustomAttributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
						Freetext: &metadata_models.NullableString{
							Nil: true,
						},
						Attributes: &metadata_models.NullableAttributes{
							Nil: true,
						},
					},
					Attributes: &attributes,
				},
			},
		},
		Observer: &metadata_models.ObserverSet{
			Observers: []metadata_models.Observer{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observer_1_alias",
						Accession: datasetName + "_observer_1_accession",
					},
					ObserverType: new("Human"),
					Attributes:   &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_observer_2_alias",
						Accession: datasetName + "_observer_2_accession",
					},
					ObserverType: new("Human"),
					Attributes:   &attributes,
				},
			},
		},
		Policy: &metadata_models.PolicySet{
			Policies: []metadata_models.Policy{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_policy_1_alias",
						Accession: datasetName + "_policy_1_accession",
					},
					DatasetRef: metadata_models.Reference{
						Alias:     datasetName + "_alias",
						Accession: datasetName + "_accession",
					},
					Attributes: attributes,
				},
			},
		},
		Sample: &metadata_models.SampleSet{
			BiologicalBeings: []metadata_models.BiologicalBeing{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_biological_being_1_alias",
						Accession: datasetName + "_biological_being_1_accession",
					},
					Attributes: attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_biological_being_2_alias",
						Accession: datasetName + "_biological_being_2_accession",
					},
					Attributes: attributes,
				},
			},
			Cases: []metadata_models.Case{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_case_1_alias",
						Accession: datasetName + "_case_1_accession",
					},
					BiologicalBeingRef: metadata_models.Reference{
						Alias:     datasetName + "_biological_being_1_alias",
						Accession: datasetName + "_biological_being_1_accession",
					},
					Attributes: &attributes,
				},
			},
			Specimens: []metadata_models.Specimen{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_specimen_1_alias",
						Accession: datasetName + "_specimen_1_accession",
					},
					ExtractedFromRef: metadata_models.Reference{
						Alias:     datasetName + "_biological_being_1_alias",
						Accession: datasetName + "_biological_being_1_accession",
					},
					PartOfCaseRef: &metadata_models.Reference{
						Alias:     datasetName + "_case_1_alias",
						Accession: datasetName + "_case_1_accession",
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_specimen_2_alias",
						Accession: datasetName + "_specimen_2_accession",
					},
					ExtractedFromRef: metadata_models.Reference{
						Alias:     datasetName + "_biological_being_2_alias",
						Accession: datasetName + "_biological_being_2_accession",
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_specimen_3_alias",
						Accession: datasetName + "_specimen_3_accession",
					},
					ExtractedFromRef: metadata_models.Reference{
						Alias:     datasetName + "_biological_being_2_alias",
						Accession: datasetName + "_biological_being_2_accession",
					},
					Attributes: &attributes,
				},
			},
			Blocks: []metadata_models.Block{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_block_1_alias",
						Accession: datasetName + "_block_1_accession",
					},
					SampledFromRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_specimen_1_alias",
							Accession: datasetName + "_specimen_1_accession",
						}, {
							Alias:     datasetName + "_specimen_2_alias",
							Accession: datasetName + "_specimen_2_accession",
						},
					},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_block_2_alias",
						Accession: datasetName + "_block_2_accession",
					},
					SampledFromRef: []metadata_models.Reference{
						{
							Alias:     datasetName + "_specimen_3_alias",
							Accession: datasetName + "_specimen_3_accession",
						},
					},
					Attributes: &attributes,
				},
			},
			Slides: []metadata_models.Slide{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_slide_1_alias",
						Accession: datasetName + "_slide_1_accession",
					},
					CreatedFromRef: metadata_models.Reference{
						Alias:     datasetName + "_block_1_alias",
						Accession: datasetName + "_block_1_accession",
					},
					StainingInformationRef: metadata_models.Reference{
						Alias:     datasetName + "_stain_1_alias",
						Accession: datasetName + "_stain_1_accession"},
					Attributes: &attributes,
				}, {
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_slide_2_alias",
						Accession: datasetName + "_slide_2_accession",
					},
					CreatedFromRef: metadata_models.Reference{
						Alias:     datasetName + "_block_2_alias",
						Accession: datasetName + "_block_2_accession",
					},
					StainingInformationRef: metadata_models.Reference{
						Alias:     datasetName + "_stain_1_alias",
						Accession: datasetName + "_stain_1_accession"},
					Attributes: &attributes,
				},
			},
		},
		Staining: &metadata_models.StainingSet{
			Staining: []metadata_models.Staining{
				{
					ObjectType: metadata_models.ObjectType{
						Alias:     datasetName + "_stain_1_alias",
						Accession: datasetName + "_stain_1_accession",
					},
					ProcedureInformation: &metadata_models.Attributes{
						StringAttributes: []metadata_models.StringAttribute{
							{
								Tag: "attr_1",
								Value: &metadata_models.NullableString{
									Value: nil,
									Nil:   true,
								},
							},
						},
						NumericAttributes:     nil,
						MeasurementAttributes: nil,
						CodeAttributes:        nil,
						SetAttributes:         nil,
					},
					Stain:      nil,
					Attributes: &attributes,
				},
			},
		},
	}
}

func TestBuildOnDemandDatasetObservations(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		imageAccessions       map[string]struct{}
		wantObservations      []string
		wantObservers         []string
		wantSpecimens         []string
		wantBiologicalBeings  []string
		wantCases             []string
		wantNoObserverMetdata bool
	}{
		{
			name:            "image_1",
			imageAccessions: map[string]struct{}{"dataset1_image_1_accession": {}},
			// observation_4 and observation_5 reference accessions of the wrong entity type and should not be included
			wantObservations: []string{
				"dataset1_observation_1_accession", // image
				"dataset1_observation_2_accession", // block
				"dataset1_observation_3_accession", // specimen
				"dataset1_observation_6_accession", // biological being
				"dataset1_observation_7_accession", // case
			},
			wantObservers:        []string{"dataset1_observer_1_accession", "dataset1_observer_2_accession"},
			wantSpecimens:        []string{"dataset1_specimen_1_accession", "dataset1_specimen_2_accession"},
			wantBiologicalBeings: []string{"dataset1_biological_being_1_accession", "dataset1_biological_being_2_accession"},
			wantCases:            []string{"dataset1_case_1_accession"},
		}, {
			name:                  "image_2",
			imageAccessions:       map[string]struct{}{"dataset1_image_2_accession": {}},
			wantObservations:      nil,
			wantNoObserverMetdata: true,
			wantSpecimens:         []string{"dataset1_specimen_3_accession"},
			wantBiologicalBeings:  []string{"dataset1_biological_being_2_accession"},
			wantCases:             nil,
		}, {
			name:            "image_2_and_3_same_slide",
			imageAccessions: map[string]struct{}{"dataset1_image_2_accession": {}, "dataset1_image_3_accession": {}},
			// image_2 and image_3 are images of the same slide, sample entities should not be duplicated
			wantObservations:      nil,
			wantNoObserverMetdata: true,
			wantSpecimens:         []string{"dataset1_specimen_3_accession"},
			wantBiologicalBeings:  []string{"dataset1_biological_being_2_accession"},
			wantCases:             nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			originDataset := generateTestOriginDataset("dataset1")

			onDemandDataset := buildOnDemandDataset(
				context.Background(),
				map[string]*models.OriginDataset{"dataset1": originDataset},
				map[string]map[string]struct{}{"dataset1": tc.imageAccessions},
			)

			// The origin dataset should not be modified when building the on demand dataset
			assert.Equal(t, generateTestOriginDataset("dataset1"), originDataset)

			var gotObservations []string
			for _, observation := range onDemandDataset.ObservationMetadata.MetadataSet.Observations {
				gotObservations = append(gotObservations, observation.Accession)

				assert.Equal(t, observation.Accession, observation.Alias)
				for _, ref := range []*metadata_models.Reference{
					observation.ImageRef,
					observation.SlideRef,
					observation.BlockRef,
					observation.SpecimenRef,
					observation.BiologicalBeingRef,
					observation.CaseRef,
				} {
					if ref != nil {
						assert.Equal(t, ref.Accession, ref.Alias)
					}
				}
				for _, ref := range observation.ObserverRef {
					assert.Equal(t, ref.Accession, ref.Alias)
				}
			}
			assert.ElementsMatch(t, tc.wantObservations, gotObservations)

			var gotObservationRefs []string
			for _, ref := range onDemandDataset.DatasetMetadata.MetadataSet.Dataset[0].ObservationRef {
				assert.Equal(t, ref.Accession, ref.Alias)
				gotObservationRefs = append(gotObservationRefs, ref.Accession)
			}
			assert.ElementsMatch(t, tc.wantObservations, gotObservationRefs)

			if tc.wantNoObserverMetdata {
				assert.Nil(t, onDemandDataset.ObserverMetadata)
			} else if assert.NotNil(t, onDemandDataset.ObserverMetadata) {
				var gotObservers []string
				for _, observer := range onDemandDataset.ObserverMetadata.MetadataSet.Observers {
					assert.Equal(t, observer.Accession, observer.Alias)
					gotObservers = append(gotObservers, observer.Accession)
				}
				assert.ElementsMatch(t, tc.wantObservers, gotObservers)
			}

			var gotSpecimens, gotBiologicalBeings, gotCases []string
			for _, specimen := range onDemandDataset.SampleMetadata.MetadataSet.Specimens {
				gotSpecimens = append(gotSpecimens, specimen.Accession)
			}
			for _, biologicalBeing := range onDemandDataset.SampleMetadata.MetadataSet.BiologicalBeings {
				gotBiologicalBeings = append(gotBiologicalBeings, biologicalBeing.Accession)
			}
			for _, mdCase := range onDemandDataset.SampleMetadata.MetadataSet.Cases {
				gotCases = append(gotCases, mdCase.Accession)
			}
			assert.ElementsMatch(t, tc.wantSpecimens, gotSpecimens)
			assert.ElementsMatch(t, tc.wantBiologicalBeings, gotBiologicalBeings)
			assert.ElementsMatch(t, tc.wantCases, gotCases)
		})
	}
}
