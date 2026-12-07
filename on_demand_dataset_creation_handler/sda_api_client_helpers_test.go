package on_demand_dataset_creation_handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/NBISweden/bp-dod-sda-gateway/database"
	"github.com/NBISweden/bp-dod-sda-gateway/models"
	"github.com/NBISweden/bp-dod-sda-gateway/models/metadata_models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockDatabase struct {
	mock.Mock
}

func (m *mockDatabase) Commit() error {
	args := m.Called()

	return args.Error(0)
}

func (m *mockDatabase) Rollback() error {
	args := m.Called()

	return args.Error(0)
}

func (m *mockDatabase) BeginTransaction(_ context.Context) (database.Transaction, error) {
	args := m.Called()

	return args.Get(0).(*mockDatabase), args.Error(1)
}

func (m *mockDatabase) Close() error {
	args := m.Called()

	return args.Error(0)
}

func (m *mockDatabase) SchemaVersion() (uint, error) {
	args := m.Called()

	return args.Get(0).(uint), args.Error(1)
}

func (m *mockDatabase) Ping(_ context.Context) error {
	args := m.Called()

	return args.Error(0)
}

func (m *mockDatabase) GetOriginDataset(_ context.Context, accession string) (*models.OriginDataset, error) {
	args := m.Called(accession)

	return args.Get(0).(*models.OriginDataset), args.Error(1)
}

func (m *mockDatabase) GetOriginDatasetAccessionFromImageAccession(_ context.Context, imageAccession string) (string, error) {
	args := m.Called(imageAccession)

	return args.String(0), args.Error(1)
}

func (m *mockDatabase) UpsertOriginDataset(_ context.Context, originDataset *models.OriginDataset) error {
	args := m.Called(originDataset.Accession, originDataset.RemsWorkflowID, originDataset.RemsOrganisationID)

	return args.Error(0)
}

func (m *mockDatabase) InsertOnDemandDataset(_ context.Context, onDemandDataset *models.OnDemandDataset, imageAccessionHash string) error {
	args := m.Called(onDemandDataset.Accession, imageAccessionHash)

	return args.Error(0)
}

func (m *mockDatabase) InsertOnDemandDatasetImage(_ context.Context, onDemandDatasetAccession, imageAccession string) error {
	args := m.Called(onDemandDatasetAccession, imageAccession)

	return args.Error(0)
}

func (m *mockDatabase) UpsertDatasetImage(_ context.Context, datasetAccession, imageAccession string) error {
	args := m.Called(datasetAccession, imageAccession)

	return args.Error(0)
}

func (m *mockDatabase) UpsertImageFile(_ context.Context, datasetAccession, imageAccession, fileAccession, baseFileName string) error {
	args := m.Called(datasetAccession, imageAccession, fileAccession, baseFileName)

	return args.Error(0)
}

func (m *mockDatabase) ListUnreleasedOnDemandDatasetMetadataFiles(_ context.Context) (map[string]map[metadata_models.MetadataFileType]string, error) {
	args := m.Called()

	return args.Get(0).(map[string]map[metadata_models.MetadataFileType]string), args.Error(1)
}

func (m *mockDatabase) ListOnDemandDatasetImageFiles(_ context.Context, datasetAccession string) (map[string]map[string]string, error) {
	args := m.Called(datasetAccession)

	return args.Get(0).(map[string]map[string]string), args.Error(1)
}

func (m *mockDatabase) GetOnDemandDatasetRemsMetadata(_ context.Context, datasetAccession string) (*metadata_models.RemsSet, error) {
	args := m.Called(datasetAccession)

	return args.Get(0).(*metadata_models.RemsSet), args.Error(1)
}

func (m *mockDatabase) GetOnDemandDatasetFromImageAccessionsHash(_ context.Context, imageAccessionHash string) (string, bool, error) {
	args := m.Called(imageAccessionHash)

	return args.String(0), args.Bool(1), args.Error(2)
}

func (m *mockDatabase) IsOnDemandDatasetReleased(_ context.Context, dodDatasetAccession string) (bool, error) {
	args := m.Called(dodDatasetAccession)

	return args.Bool(0), args.Error(1)
}

func (m *mockDatabase) SetOnDemandDatasetReleased(_ context.Context, datasetAccession string) error {
	args := m.Called(datasetAccession)

	return args.Error(0)
}

func (m *mockDatabase) InsertOnDemandDatasetRequest(_ context.Context, user, email, datasetAccession, label string) error {
	args := m.Called(user, email, datasetAccession, label)

	return args.Error(0)
}

func (m *mockDatabase) ListUsersOnDemandDatasetRequests(_ context.Context, user string) ([]*models.OnDemandDatasetRequest, error) {
	args := m.Called(user)

	return args.Get(0).([]*models.OnDemandDatasetRequest), args.Error(1)
}

func (m *mockDatabase) ListUserEmailsByDatasetAccession(_ context.Context, datasetAccession string) ([]string, error) {
	args := m.Called(datasetAccession)

	return args.Get(0).([]string), args.Error(1)
}

func (m *mockDatabase) GetOriginDatasetSyncCursor(_ context.Context) (time.Time, error) {
	args := m.Called()

	return args.Get(0).(time.Time), args.Error(1)
}

func (m *mockDatabase) SetOriginDatasetSyncCursor(_ context.Context, cursor time.Time) error {
	args := m.Called(cursor)

	return args.Error(0)
}

type mockRoundTripper struct {
	requestsSeen []datasetCreateReq

	mock.Mock
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	var parsedReq datasetCreateReq
	if err := json.NewDecoder(req.Body).Decode(&parsedReq); err != nil {
		return nil, err
	}
	m.requestsSeen = append(m.requestsSeen, parsedReq)

	args := m.Called(req.Method, req.URL.Path)

	return args.Get(0).(*http.Response), args.Error(1)
}

func TestTriggerDatasetCreation(t *testing.T) {
	type testCase struct {
		name                        string
		datasetAccessionId          string
		metadataFiles               map[metadata_models.MetadataFileType]string
		newMockDatabase             func() *mockDatabase
		newMockRoundTripper         func() *mockRoundTripper
		mockRoundTripperAssert      func(*testing.T, *mockRoundTripper)
		datasetCreateFilesBatchSize int
		expectedFilesToBeCreated    int
		expectedError               error
	}

	for _, tc := range []testCase{
		{
			name:               "only_metadata_files_one_call",
			datasetAccessionId: "123",
			metadataFiles: map[metadata_models.MetadataFileType]string{
				metadata_models.MetadataFileTypeDataset:     "1",
				metadata_models.MetadataFileTypeImage:       "2",
				metadata_models.MetadataFileTypeObservation: "3",
			},
			newMockDatabase: func() *mockDatabase {
				md := new(mockDatabase)
				md.On("ListOnDemandDatasetImageFiles", "123").Return(map[string]map[string]string{}, nil).Once()

				return md
			},
			newMockRoundTripper: func() *mockRoundTripper {
				mrt := &mockRoundTripper{}

				mrt.On("RoundTrip", "POST", "dataset/create").Return(&http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil).Once()

				return mrt
			},
			mockRoundTripperAssert: func(t *testing.T, mrt *mockRoundTripper) {
				mrt.AssertExpectations(t)
				assert.Len(t, mrt.requestsSeen, 1)
				assert.ElementsMatch(t, mrt.requestsSeen[0].FileAccessionIDs, []string{"1", "2", "3"})
				assert.Equal(t, mrt.requestsSeen[0].FileDownloadPaths, map[string]string{
					"1": "123/METADATA/dataset.xml.c4gh",
					"2": "123/METADATA/image.xml.c4gh",
					"3": "123/METADATA/observation.xml.c4gh",
				})
			},
			datasetCreateFilesBatchSize: 3,
			expectedError:               nil,
			expectedFilesToBeCreated:    3,
		}, {
			name:               "no_metadata_files_multiple_calls",
			datasetAccessionId: "123",
			metadataFiles:      nil,
			newMockDatabase: func() *mockDatabase {
				md := new(mockDatabase)
				md.On("ListOnDemandDatasetImageFiles", "123").Return(map[string]map[string]string{
					"image_1": {
						"image_1_file_1": "path_to_image_1_file_1",
						"image_1_file_2": "path_to_image_1_file_2",
						"image_1_file_3": "path_to_image_1_file_3",
					},
					"image_2": {
						"image_2_file_1": "path_to_image_2_file_1",
						"image_2_file_2": "path_to_image_2_file_2",
						"image_2_file_3": "path_to_image_2_file_3",
					},
					"image_3": {
						"image_3_file_1": "path_to_image_3_file_1",
						"image_3_file_2": "path_to_image_3_file_2",
						"image_3_file_3": "path_to_image_3_file_3",
					},
				}, nil).Once()

				return md
			},
			newMockRoundTripper: func() *mockRoundTripper {
				mrt := &mockRoundTripper{}

				mrt.On("RoundTrip", "POST", "dataset/create").Return(&http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil).Times(3)

				return mrt
			},
			mockRoundTripperAssert: func(t *testing.T, mrt *mockRoundTripper) {
				mrt.AssertExpectations(t)
				assert.Len(t, mrt.requestsSeen, 3)
				assert.ElementsMatch(t, append(mrt.requestsSeen[0].FileAccessionIDs, append(mrt.requestsSeen[1].FileAccessionIDs, mrt.requestsSeen[2].FileAccessionIDs...)...), []string{"image_1_file_1", "image_1_file_2", "image_1_file_3", "image_2_file_1", "image_2_file_2", "image_2_file_3", "image_3_file_1", "image_3_file_2", "image_3_file_3"})
				assert.Equal(t,
					map[string]string{
						"image_1_file_1": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_1.c4gh",
						"image_1_file_2": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_2.c4gh",
						"image_1_file_3": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_3.c4gh",
						"image_2_file_1": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_1.c4gh",
						"image_2_file_2": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_2.c4gh",
						"image_2_file_3": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_3.c4gh",
						"image_3_file_1": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_1.c4gh",
						"image_3_file_2": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_2.c4gh",
						"image_3_file_3": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_3.c4gh",
					},
					mergeMaps(
						mrt.requestsSeen[0].FileDownloadPaths,
						mrt.requestsSeen[1].FileDownloadPaths,
						mrt.requestsSeen[2].FileDownloadPaths,
					),
				)
			},
			datasetCreateFilesBatchSize: 3,
			expectedError:               nil,
			expectedFilesToBeCreated:    9,
		}, {
			name:               "1_call",
			datasetAccessionId: "123",
			newMockDatabase: func() *mockDatabase {
				md := new(mockDatabase)
				md.On("ListOnDemandDatasetImageFiles", "123").Return(map[string]map[string]string{
					"image_1": {
						"image_1_file_1": "path_to_image_1_file_1",
						"image_1_file_2": "path_to_image_1_file_2",
						"image_1_file_3": "path_to_image_1_file_3",
					},
					"image_2": {
						"image_2_file_1": "path_to_image_2_file_1",
						"image_2_file_2": "path_to_image_2_file_2",
						"image_2_file_3": "path_to_image_2_file_3",
					},
					"image_3": {
						"image_3_file_1": "path_to_image_3_file_1",
						"image_3_file_2": "path_to_image_3_file_2",
						"image_3_file_3": "path_to_image_3_file_3",
					},
				}, nil).Once()

				return md
			},
			metadataFiles: map[metadata_models.MetadataFileType]string{
				metadata_models.MetadataFileTypeDataset:     "1",
				metadata_models.MetadataFileTypeImage:       "2",
				metadata_models.MetadataFileTypeObservation: "3",
			},
			newMockRoundTripper: func() *mockRoundTripper {
				mrt := &mockRoundTripper{}

				mrt.On("RoundTrip", "POST", "dataset/create").Return(&http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil).Once()

				return mrt
			},
			mockRoundTripperAssert: func(t *testing.T, mrt *mockRoundTripper) {
				mrt.AssertExpectations(t)
				assert.Len(t, mrt.requestsSeen, 1)
				assert.ElementsMatch(t, mrt.requestsSeen[0].FileAccessionIDs, []string{"1", "2", "3", "image_1_file_1", "image_1_file_2", "image_1_file_3", "image_2_file_1", "image_2_file_2", "image_2_file_3", "image_3_file_1", "image_3_file_2", "image_3_file_3"})
				assert.Equal(t,
					map[string]string{
						"1":              "123/METADATA/dataset.xml.c4gh",
						"2":              "123/METADATA/image.xml.c4gh",
						"3":              "123/METADATA/observation.xml.c4gh",
						"image_1_file_1": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_1.c4gh",
						"image_1_file_2": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_2.c4gh",
						"image_1_file_3": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_3.c4gh",
						"image_2_file_1": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_1.c4gh",
						"image_2_file_2": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_2.c4gh",
						"image_2_file_3": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_3.c4gh",
						"image_3_file_1": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_1.c4gh",
						"image_3_file_2": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_2.c4gh",
						"image_3_file_3": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_3.c4gh",
					},
					mrt.requestsSeen[0].FileDownloadPaths,
				)
			},
			datasetCreateFilesBatchSize: 15,
			expectedError:               nil,
			expectedFilesToBeCreated:    12,
		}, {
			name:               "many_calls",
			datasetAccessionId: "123",
			newMockDatabase: func() *mockDatabase {
				md := new(mockDatabase)
				md.On("ListOnDemandDatasetImageFiles", "123").Return(map[string]map[string]string{
					"image_1": {
						"image_1_file_1": "path_to_image_1_file_1",
						"image_1_file_2": "path_to_image_1_file_2",
						"image_1_file_3": "path_to_image_1_file_3",
					},
					"image_2": {
						"image_2_file_1": "path_to_image_2_file_1",
						"image_2_file_2": "path_to_image_2_file_2",
						"image_2_file_3": "path_to_image_2_file_3",
					},
					"image_3": {
						"image_3_file_1": "path_to_image_3_file_1",
						"image_3_file_2": "path_to_image_3_file_2",
						"image_3_file_3": "path_to_image_3_file_3",
					},
				}, nil).Once()

				return md
			},
			metadataFiles: map[metadata_models.MetadataFileType]string{
				metadata_models.MetadataFileTypeDataset:     "1",
				metadata_models.MetadataFileTypeImage:       "2",
				metadata_models.MetadataFileTypeObservation: "3",
			},
			newMockRoundTripper: func() *mockRoundTripper {
				mrt := &mockRoundTripper{}

				mrt.On("RoundTrip", "POST", "dataset/create").Return(&http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil).Times(12)

				return mrt
			},
			mockRoundTripperAssert: func(t *testing.T, mrt *mockRoundTripper) {
				mrt.AssertExpectations(t)
				assert.Len(t, mrt.requestsSeen, 12)

				assert.ElementsMatch(t,
					append(mrt.requestsSeen[0].FileAccessionIDs,
						append(mrt.requestsSeen[1].FileAccessionIDs,
							append(mrt.requestsSeen[2].FileAccessionIDs,
								append(mrt.requestsSeen[3].FileAccessionIDs,
									append(mrt.requestsSeen[4].FileAccessionIDs,
										append(mrt.requestsSeen[5].FileAccessionIDs,
											append(mrt.requestsSeen[6].FileAccessionIDs,
												append(mrt.requestsSeen[7].FileAccessionIDs,
													append(mrt.requestsSeen[8].FileAccessionIDs,
														append(mrt.requestsSeen[9].FileAccessionIDs,
															append(mrt.requestsSeen[10].FileAccessionIDs,
																mrt.requestsSeen[11].FileAccessionIDs...)...)...)...)...)...)...)...)...)...)...),
					[]string{"1", "2", "3", "image_1_file_1", "image_1_file_2", "image_1_file_3", "image_2_file_1", "image_2_file_2", "image_2_file_3", "image_3_file_1", "image_3_file_2", "image_3_file_3"})
				assert.Equal(t,
					map[string]string{
						"1":              "123/METADATA/dataset.xml.c4gh",
						"2":              "123/METADATA/image.xml.c4gh",
						"3":              "123/METADATA/observation.xml.c4gh",
						"image_1_file_1": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_1.c4gh",
						"image_1_file_2": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_2.c4gh",
						"image_1_file_3": "123/IMAGES/IMAGE_image_1/path_to_image_1_file_3.c4gh",
						"image_2_file_1": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_1.c4gh",
						"image_2_file_2": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_2.c4gh",
						"image_2_file_3": "123/IMAGES/IMAGE_image_2/path_to_image_2_file_3.c4gh",
						"image_3_file_1": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_1.c4gh",
						"image_3_file_2": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_2.c4gh",
						"image_3_file_3": "123/IMAGES/IMAGE_image_3/path_to_image_3_file_3.c4gh",
					},
					mergeMaps(
						mrt.requestsSeen[0].FileDownloadPaths,
						mrt.requestsSeen[1].FileDownloadPaths,
						mrt.requestsSeen[2].FileDownloadPaths,
						mrt.requestsSeen[3].FileDownloadPaths,
						mrt.requestsSeen[4].FileDownloadPaths,
						mrt.requestsSeen[5].FileDownloadPaths,
						mrt.requestsSeen[6].FileDownloadPaths,
						mrt.requestsSeen[7].FileDownloadPaths,
						mrt.requestsSeen[8].FileDownloadPaths,
						mrt.requestsSeen[9].FileDownloadPaths,
						mrt.requestsSeen[10].FileDownloadPaths,
						mrt.requestsSeen[11].FileDownloadPaths,
					),
				)
			},
			datasetCreateFilesBatchSize: 1,
			expectedError:               nil,
			expectedFilesToBeCreated:    12,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mrt := tc.newMockRoundTripper()
			dmfhTester := &onDemandDatasatCreationHandler{
				ctx: nil, // not needed for triggerDatasetCreation test
				httpClient: &http.Client{
					Transport: mrt,
				},
				transferManagerClient: nil,        // not needed for triggerDatasetCreation test
				c4ghPublicKey:         [32]byte{}, // not needed for triggerDatasetCreation test
				uploadUser:            tc.name,
			}
			old := datasetCreateFilesBatchSize
			datasetCreateFilesBatchSize = tc.datasetCreateFilesBatchSize
			t.Cleanup(func() {
				datasetCreateFilesBatchSize = old
			})

			mockDb := tc.newMockDatabase()
			database.RegisterDatabase(mockDb)

			filesToBeCreated, err := dmfhTester.triggerDatasetCreation(
				context.Background(),
				tc.datasetAccessionId,
				tc.metadataFiles,
			)
			assert.Equal(t, tc.expectedError, err)
			assert.Equal(t, tc.expectedFilesToBeCreated, filesToBeCreated)

			tc.mockRoundTripperAssert(t, mrt)
			mockDb.AssertExpectations(t)
		})
	}
}

func mergeMaps[K comparable, V any](maps ...map[K]V) map[K]V {
	out := make(map[K]V)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}

	return out
}
