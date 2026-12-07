package dataset_on_demand_service

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/NBISweden/bp-dod-sda-gateway/models"
	"github.com/NBISweden/bp-dod-sda-gateway/models/metadata_models"
	"github.com/NBISweden/bp-dod-sda-gateway/pkg/accession"
	"github.com/NBISweden/bp-dod-sda-gateway/pkg/observability"
)

// buildOnDemandDataset builds the On Demand Dataset from the origin dataset and the selected images
// All the aliases in the resulting metadata will be replaced with the relative accession to ensure the aliases for the entities are unique within the created dataset
// Origin datasets can be of metadata standard v2.0.0 or v3.0.0, the resulting metadata is always generated as v3.0.0
func buildOnDemandDataset(ctx context.Context, originDatasets map[string]*models.OriginDataset, datasetImages map[string]map[string]struct{}) *models.OnDemandDataset {
	_, span := observability.StartSpan(ctx, "buildOnDemandDataset")
	defer span.End()

	datasetAccession := accession.GenerateAccession(accession.Dataset)

	dodDatasetMetadata := &models.OnDemandDataset{
		Accession:               datasetAccession,
		OriginDatasetAccessions: make([]string, 0, len(originDatasets)),
		DatasetMetadata: models.MetadataFile[*metadata_models.DatasetSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: nil, // Populated based on selected images and any linked observations
		},
		ImageMetadata: models.MetadataFile[*metadata_models.ImageSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: new(metadata_models.ImageSet),
		},
		ObservationMetadata: models.MetadataFile[*metadata_models.ObservationSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: new(metadata_models.ObservationSet),
		},
		ObserverMetadata: nil, // Populated if observers are to be included in dod dataset
		PolicyMetadata: models.MetadataFile[*metadata_models.PolicySet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: &metadata_models.PolicySet{},
		},
		RemsMetadata: models.MetadataFile[*metadata_models.RemsSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: new(metadata_models.RemsSet),
		},
		SampleMetadata: models.MetadataFile[*metadata_models.SampleSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: new(metadata_models.SampleSet),
		},
		StainingMetadata: models.MetadataFile[*metadata_models.StainingSet]{
			Accession:   accession.GenerateAccession(accession.File),
			MetadataSet: new(metadata_models.StainingSet),
		},
	}

	// store objects in map with accession -> object to ensure no duplicates in case multiple images reference same entities
	entities := newSampleEntities()
	observations := make(map[string]metadata_models.Observation)
	// accessions of the images and sample entities included in the on demand dataset, used to find the observations to include
	included := newIncludedAccessions()
	observers := make(map[string]metadata_models.Observer)
	remsEntries := make(map[int]metadata_models.Rems)

	for originDatasetAccession, originDataset := range originDatasets {
		dodDatasetMetadata.OriginDatasetAccessions = append(dodDatasetMetadata.OriginDatasetAccessions, originDatasetAccession)

		// Just add policies from one origin dataset as they should all be the same
		if len(originDataset.Policy.Policies) != 0 {
			policy := originDataset.Policy.Policies[0]
			policy.Alias = policy.Accession
			policy.DatasetRef = metadata_models.Reference{
				Alias:     dodDatasetMetadata.Accession,
				Accession: dodDatasetMetadata.Accession,
			}
			dodDatasetMetadata.PolicyMetadata.MetadataSet.Policies = []metadata_models.Policy{policy}
		}

		if remsEntry, ok := remsEntries[originDataset.RemsWorkflowID]; ok {
			remsEntry.Attributes.Value.SetAttributes[0].Value.Value.StringAttributes = append(
				remsEntry.Attributes.Value.SetAttributes[0].Value.Value.StringAttributes,
				metadata_models.StringAttribute{
					Tag: "origin_dataset",
					Value: &metadata_models.NullableString{
						Value: &originDatasetAccession,
					},
				},
			)
			remsEntries[originDataset.RemsWorkflowID] = remsEntry
		} else {
			remsAccession := accession.GenerateAccession(accession.File)
			remsEntries[originDataset.RemsWorkflowID] = metadata_models.Rems{
				ObjectType: metadata_models.ObjectType{
					Alias:     remsAccession,
					Accession: remsAccession,
				},
				WorkflowId:     fmt.Sprintf("%d", originDataset.RemsWorkflowID),
				OrganisationId: originDataset.RemsOrganisationID,
				DatasetRef: metadata_models.Reference{
					Alias:     datasetAccession,
					Accession: datasetAccession,
				},
				Attributes: &metadata_models.NullableAttributes{
					Value: &metadata_models.Attributes{
						StringAttributes:      nil,
						NumericAttributes:     nil,
						MeasurementAttributes: nil,
						CodeAttributes:        nil,
						SetAttributes: []metadata_models.SetAttribute{
							{
								Tag: "origin_datasets",
								Value: &metadata_models.NullableAttributes{
									Value: &metadata_models.Attributes{
										StringAttributes: []metadata_models.StringAttribute{
											{
												Tag: "origin_dataset",
												Value: &metadata_models.NullableString{
													Value: &originDatasetAccession,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			}
		}

		index := newOriginDatasetIndex(originDataset)

		for imageAccession := range datasetImages[originDatasetAccession] {
			image, ok := index.images[imageAccession]
			if !ok {
				continue
			}
			image.Files.Files = slices.Clone(image.Files.Files)
			for i := range image.Files.Files {
				image.Files.Files[i].Filename = fmt.Sprintf("IMAGES/IMAGE_%s/%s", image.Accession, filepath.Base(image.Files.Files[i].Filename))
				// The checksum of the encrypted file is not relevant as files are re-encrypted with the users key before download
				image.Files.Files[i].Checksum = ""
			}
			image.Alias = image.Accession
			image.ImageOf.Alias = image.ImageOf.Accession
			dodDatasetMetadata.ImageMetadata.MetadataSet.Images = append(dodDatasetMetadata.ImageMetadata.MetadataSet.Images, image)
			included.images[image.Accession] = struct{}{}

			entities.addSampleChain(index, image.ImageOf.Accession, included)
		}

		for _, observation := range originDataset.Observation.Observations {
			if !observationLinkedTo(&observation, included) {
				continue
			}
			observation = normaliseObservation(observation)
			observations[observation.Accession] = observation

			for _, observerRef := range observation.ObserverRef {
				observer, ok := index.observers[observerRef.Accession]
				if !ok {
					continue
				}
				observer.Alias = observer.Accession
				// OBSERVER_TYPE only exists in v2.0.0
				observer.ObserverType = nil
				observers[observer.Accession] = observer
			}
		}
	}

	dodDatasetMetadata.DatasetMetadata.MetadataSet = &metadata_models.DatasetSet{
		Dataset: []metadata_models.Dataset{
			{
				ObjectType: metadata_models.ObjectType{
					Alias:     dodDatasetMetadata.Accession,
					Accession: dodDatasetMetadata.Accession,
				},
				Title:                    "On Demand Dataset",
				ShortName:                "On Demand Dataset",
				Description:              new("On Demand Dataset"),
				Version:                  "1.0.0",
				MetadataStandard:         metadata_models.GeneratedMetadataStandard,
				DatasetOwnerContactEmail: nil,
				DatasetType:              []string{"Whole slide imaging"},
				BigpictureNode:           new(metadata_models.BigpictureNodeOther),
				ImageRef:                 nil,
				AnnotationRef:            nil,
				ObservationRef:           nil,
				ComplementsDatasetRef:    nil,
				LandingPageRef:           nil,
				Attributes: &metadata_models.NullableAttributes{
					Value: &metadata_models.Attributes{
						StringAttributes: []metadata_models.StringAttribute{
							{
								Tag: "tox_study_duration",
								Value: &metadata_models.NullableString{
									Value: nil, // TODO validate what this value should be
									Nil:   true,
								},
							},
						},
					},
					Nil: false,
				},
			},
		},
	}

	for _, image := range dodDatasetMetadata.ImageMetadata.MetadataSet.Images {
		dodDatasetMetadata.DatasetMetadata.MetadataSet.Dataset[0].ImageRef = append(dodDatasetMetadata.DatasetMetadata.MetadataSet.Dataset[0].ImageRef, metadata_models.Reference{
			Alias:     image.Alias,
			Accession: image.Accession,
		})
	}

	for _, slide := range entities.slides {
		dodDatasetMetadata.SampleMetadata.MetadataSet.Slides = append(dodDatasetMetadata.SampleMetadata.MetadataSet.Slides, slide)
	}
	for _, block := range entities.blocks {
		dodDatasetMetadata.SampleMetadata.MetadataSet.Blocks = append(dodDatasetMetadata.SampleMetadata.MetadataSet.Blocks, block)
	}
	for _, specimen := range entities.specimens {
		dodDatasetMetadata.SampleMetadata.MetadataSet.Specimens = append(dodDatasetMetadata.SampleMetadata.MetadataSet.Specimens, specimen)
	}
	for _, biologicalBeing := range entities.biologicalBeings {
		dodDatasetMetadata.SampleMetadata.MetadataSet.BiologicalBeings = append(dodDatasetMetadata.SampleMetadata.MetadataSet.BiologicalBeings, biologicalBeing)
	}
	for _, mdCase := range entities.cases {
		dodDatasetMetadata.SampleMetadata.MetadataSet.Cases = append(dodDatasetMetadata.SampleMetadata.MetadataSet.Cases, mdCase)
	}
	for _, staining := range entities.stainings {
		dodDatasetMetadata.StainingMetadata.MetadataSet.Staining = append(dodDatasetMetadata.StainingMetadata.MetadataSet.Staining, staining)
	}

	for _, observation := range observations {
		dodDatasetMetadata.ObservationMetadata.MetadataSet.Observations = append(dodDatasetMetadata.ObservationMetadata.MetadataSet.Observations, observation)

		dodDatasetMetadata.DatasetMetadata.MetadataSet.Dataset[0].ObservationRef = append(dodDatasetMetadata.DatasetMetadata.MetadataSet.Dataset[0].ObservationRef, metadata_models.Reference{
			Alias:     observation.Alias,
			Accession: observation.Accession,
		})
	}

	if len(observers) > 0 {
		dodDatasetMetadata.ObserverMetadata = &models.MetadataFile[*metadata_models.ObserverSet]{
			Accession: accession.GenerateAccession(accession.File),
			MetadataSet: &metadata_models.ObserverSet{
				Observers: make([]metadata_models.Observer, 0, len(observers)),
			},
		}
	}
	for _, observer := range observers {
		dodDatasetMetadata.ObserverMetadata.MetadataSet.Observers = append(dodDatasetMetadata.ObserverMetadata.MetadataSet.Observers, observer)
	}

	for _, rems := range remsEntries {
		dodDatasetMetadata.RemsMetadata.MetadataSet.Rems = append(dodDatasetMetadata.RemsMetadata.MetadataSet.Rems, rems)
	}

	return dodDatasetMetadata
}

// originDatasetIndex indexes the entities of an origin dataset by accession
type originDatasetIndex struct {
	images           map[string]metadata_models.Image
	slides           map[string]metadata_models.Slide
	blocks           map[string]metadata_models.Block
	specimens        map[string]metadata_models.Specimen
	biologicalBeings map[string]metadata_models.BiologicalBeing
	cases            map[string]metadata_models.Case
	stainings        map[string]metadata_models.Staining
	observers        map[string]metadata_models.Observer
}

func indexByAccession[T any](entities []T, accessionOf func(*T) string) map[string]T {
	index := make(map[string]T, len(entities))
	for i := range entities {
		index[accessionOf(&entities[i])] = entities[i]
	}

	return index
}

func newOriginDatasetIndex(originDataset *models.OriginDataset) *originDatasetIndex {
	index := &originDatasetIndex{
		images:           indexByAccession(originDataset.Image.Images, func(e *metadata_models.Image) string { return e.Accession }),
		slides:           indexByAccession(originDataset.Sample.Slides, func(e *metadata_models.Slide) string { return e.Accession }),
		blocks:           indexByAccession(originDataset.Sample.Blocks, func(e *metadata_models.Block) string { return e.Accession }),
		specimens:        indexByAccession(originDataset.Sample.Specimens, func(e *metadata_models.Specimen) string { return e.Accession }),
		biologicalBeings: indexByAccession(originDataset.Sample.BiologicalBeings, func(e *metadata_models.BiologicalBeing) string { return e.Accession }),
		cases:            indexByAccession(originDataset.Sample.Cases, func(e *metadata_models.Case) string { return e.Accession }),
		stainings:        indexByAccession(originDataset.Staining.Staining, func(e *metadata_models.Staining) string { return e.Accession }),
		observers:        map[string]metadata_models.Observer{},
	}
	if originDataset.Observer != nil {
		index.observers = indexByAccession(originDataset.Observer.Observers, func(e *metadata_models.Observer) string { return e.Accession })
	}

	return index
}

// sampleEntities holds the sample and staining entities included in the on demand dataset, with aliases replaced by accessions
type sampleEntities struct {
	slides           map[string]metadata_models.Slide
	blocks           map[string]metadata_models.Block
	specimens        map[string]metadata_models.Specimen
	biologicalBeings map[string]metadata_models.BiologicalBeing
	cases            map[string]metadata_models.Case
	stainings        map[string]metadata_models.Staining
}

func newSampleEntities() *sampleEntities {
	return &sampleEntities{
		slides:           make(map[string]metadata_models.Slide),
		blocks:           make(map[string]metadata_models.Block),
		specimens:        make(map[string]metadata_models.Specimen),
		biologicalBeings: make(map[string]metadata_models.BiologicalBeing),
		cases:            make(map[string]metadata_models.Case),
		stainings:        make(map[string]metadata_models.Staining),
	}
}

// addSampleChain adds the slide with slideAccession, and the staining, block, specimens, biological beings and cases it is linked to.
// The accessions of the added slide, block, specimens, biological beings and cases are added to included
func (se *sampleEntities) addSampleChain(index *originDatasetIndex, slideAccession string, included *includedAccessions) {
	slide, ok := index.slides[slideAccession]
	if !ok {
		return
	}
	slide.Alias = slide.Accession
	slide.CreatedFromRef.Alias = slide.CreatedFromRef.Accession
	slide.StainingInformationRef.Alias = slide.StainingInformationRef.Accession
	se.slides[slide.Accession] = slide
	included.slides[slide.Accession] = struct{}{}

	if staining, ok := index.stainings[slide.StainingInformationRef.Accession]; ok {
		staining.Alias = staining.Accession
		se.stainings[staining.Accession] = staining
	}

	block, ok := index.blocks[slide.CreatedFromRef.Accession]
	if !ok {
		return
	}
	block.Alias = block.Accession
	block.SampledFromRef = slices.Clone(block.SampledFromRef)
	for i := range block.SampledFromRef {
		block.SampledFromRef[i].Alias = block.SampledFromRef[i].Accession
	}
	se.blocks[block.Accession] = block
	included.blocks[block.Accession] = struct{}{}

	for _, specimenRef := range block.SampledFromRef {
		se.addSpecimen(index, specimenRef.Accession, included)
	}
}

// addSpecimen adds the specimen with specimenAccession, and the biological being and case it is linked to
func (se *sampleEntities) addSpecimen(index *originDatasetIndex, specimenAccession string, included *includedAccessions) {
	if _, ok := se.specimens[specimenAccession]; ok {
		return
	}
	specimen, ok := index.specimens[specimenAccession]
	if !ok {
		return
	}
	specimen.Alias = specimen.Accession
	specimen.ExtractedFromRef.Alias = specimen.ExtractedFromRef.Accession
	specimen.PartOfCaseRef = referenceWithAccessionAlias(specimen.PartOfCaseRef)
	se.specimens[specimen.Accession] = specimen
	included.specimens[specimen.Accession] = struct{}{}

	if biologicalBeing, ok := index.biologicalBeings[specimen.ExtractedFromRef.Accession]; ok {
		biologicalBeing.Alias = biologicalBeing.Accession
		se.biologicalBeings[biologicalBeing.Accession] = biologicalBeing
		included.biologicalBeings[biologicalBeing.Accession] = struct{}{}
	}

	if specimen.PartOfCaseRef == nil {
		return
	}
	if mdCase, ok := index.cases[specimen.PartOfCaseRef.Accession]; ok {
		mdCase.Alias = mdCase.Accession
		mdCase.BiologicalBeingRef.Alias = mdCase.BiologicalBeingRef.Accession
		se.cases[mdCase.Accession] = mdCase
		included.cases[mdCase.Accession] = struct{}{}
	}
}

// includedAccessions holds the accessions of the images and sample entities included in the on demand dataset, per entity type
type includedAccessions struct {
	images           map[string]struct{}
	slides           map[string]struct{}
	blocks           map[string]struct{}
	specimens        map[string]struct{}
	biologicalBeings map[string]struct{}
	cases            map[string]struct{}
}

func newIncludedAccessions() *includedAccessions {
	return &includedAccessions{
		images:           make(map[string]struct{}),
		slides:           make(map[string]struct{}),
		blocks:           make(map[string]struct{}),
		specimens:        make(map[string]struct{}),
		biologicalBeings: make(map[string]struct{}),
		cases:            make(map[string]struct{}),
	}
}

// observationLinkedTo returns true if the observation is about one of the included images or sample entities
func observationLinkedTo(observation *metadata_models.Observation, included *includedAccessions) bool {
	for _, link := range []struct {
		ref        *metadata_models.Reference
		accessions map[string]struct{}
	}{
		{ref: observation.ImageRef, accessions: included.images},
		{ref: observation.SlideRef, accessions: included.slides},
		{ref: observation.BlockRef, accessions: included.blocks},
		{ref: observation.SpecimenRef, accessions: included.specimens},
		{ref: observation.BiologicalBeingRef, accessions: included.biologicalBeings},
		{ref: observation.CaseRef, accessions: included.cases},
	} {
		if link.ref == nil {
			continue
		}
		if _, ok := link.accessions[link.ref.Accession]; ok {
			return true
		}
	}

	return false
}

// normaliseObservation returns a copy of the observation with all aliases replaced by accessions, without modifying the origin observation
func normaliseObservation(observation metadata_models.Observation) metadata_models.Observation {
	observation.Alias = observation.Accession
	observation.CaseRef = referenceWithAccessionAlias(observation.CaseRef)
	observation.BiologicalBeingRef = referenceWithAccessionAlias(observation.BiologicalBeingRef)
	observation.SpecimenRef = referenceWithAccessionAlias(observation.SpecimenRef)
	observation.BlockRef = referenceWithAccessionAlias(observation.BlockRef)
	observation.SlideRef = referenceWithAccessionAlias(observation.SlideRef)
	observation.ImageRef = referenceWithAccessionAlias(observation.ImageRef)
	// ANNOTATION_REF only exists in v2.0.0, annotations are not included in on demand datasets
	observation.AnnotationRef = nil
	observation.ObserverRef = slices.Clone(observation.ObserverRef)
	for i := range observation.ObserverRef {
		observation.ObserverRef[i].Alias = observation.ObserverRef[i].Accession
	}

	return observation
}

// referenceWithAccessionAlias returns a copy of ref with the alias replaced by the accession, or nil if ref is nil
func referenceWithAccessionAlias(ref *metadata_models.Reference) *metadata_models.Reference {
	if ref == nil {
		return nil
	}

	return &metadata_models.Reference{
		Alias:     ref.Accession,
		Accession: ref.Accession,
	}
}
