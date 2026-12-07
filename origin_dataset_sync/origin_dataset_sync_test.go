package origin_dataset_sync

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NBISweden/bp-dod-sda-gateway/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errTransactionStarted is returned by the stub database to signal that the dataset passed all checks and would have been persisted
var errTransactionStarted = errors.New("transaction started")

type stubDatabase struct {
	database.Database
}

func (*stubDatabase) BeginTransaction(_ context.Context) (database.Transaction, error) {
	return nil, errTransactionStarted
}

const (
	testPolicyXML = `<POLICY_SET><POLICY alias="policy"><DATASET_REF alias="ds"/><ATTRIBUTES>` +
		`<STRING_ATTRIBUTE><TAG>type_of_dataset</TAG><VALUE>Non-Clinical</VALUE></STRING_ATTRIBUTE>` +
		`</ATTRIBUTES></POLICY></POLICY_SET>`
	testRemsXML = `<REMS_SET><REMS alias="rems"><WORKFLOW_ID>1</WORKFLOW_ID><ORGANISATION_ID>org</ORGANISATION_ID>` +
		`<DATASET_REF alias="ds"/><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></REMS></REMS_SET>`
	testObservationXML = `<OBSERVATION_SET></OBSERVATION_SET>`
	testSampleXML      = `<SAMPLE_SET></SAMPLE_SET>`
	testStainingXML    = `<STAINING_SET></STAINING_SET>`
	testAnnotatorXML   = `<ANNOTATOR_SET><ANNOTATOR alias="annotator"><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATOR></ANNOTATOR_SET>`
	testOntologyXML    = `<ONTOLOGY_SET><ONTOLOGY alias="ontology"><FILES><FILE filename="o.json" filetype="json" checksum_method="SHA256" unencrypted_checksum="abc"/></FILES>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ONTOLOGY></ONTOLOGY_SET>`
	testAnnotationTaskXML = `<ANNOTATION_TASK_SET><ANNOTATION_TASK alias="task"><FILES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></ANNOTATION_TASK></ANNOTATION_TASK_SET>`
)

func testDatasetXML(metadataStandard string) string {
	return `<DATASET_SET><DATASET alias="ds"><TITLE>t</TITLE><SHORT_NAME>t</SHORT_NAME><VERSION>1</VERSION>` +
		`<METADATA_STANDARD>` + metadataStandard + `</METADATA_STANDARD>` +
		`<ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></DATASET></DATASET_SET>`
}

func testImageXML(fileAttributes string) string {
	return `<IMAGE_SET><IMAGE alias="img" accession="aa-Image-1"><IMAGE_OF alias="slide"/><IMAGE_TYPE><WSI_IMAGE/></IMAGE_TYPE><FILES>` +
		`<FILE filename="img.dcm" filetype="dcm" checksum_method="SHA256" ` + fileAttributes + `/>` +
		`</FILES><ATTRIBUTES xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:nil="true"/></IMAGE></IMAGE_SET>`
}

func testOriginDatasetFiles(metadataStandard, imageFileAttributes string) map[string]string {
	return map[string]string{
		"METADATA/dataset.xml":     testDatasetXML(metadataStandard),
		"METADATA/image.xml":       testImageXML(imageFileAttributes),
		"METADATA/policy.xml":      testPolicyXML,
		"METADATA/rems.xml":        testRemsXML,
		"METADATA/observation.xml": testObservationXML,
		"METADATA/sample.xml":      testSampleXML,
		"METADATA/staining.xml":    testStainingXML,
	}
}

func setupMetadataSubmitter(t *testing.T, files map[string]string) {
	t.Helper()

	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}
		_, _ = w.Write(buf.Bytes())
	}))
	t.Cleanup(server.Close)

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	metadataSubmitterURL = server.URL
	privateKey = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	ods.httpClient = server.Client()
}

func TestGetOriginDatasetMetadataV3Files(t *testing.T) {
	files := testOriginDatasetFiles("3.0.0", `unencrypted_checksum="abc"`)
	files["METADATA/annotator.xml"] = testAnnotatorXML
	files["METADATA/ontology.xml"] = testOntologyXML
	files["METADATA/annotation_task.xml"] = testAnnotationTaskXML
	setupMetadataSubmitter(t, files)

	zippedOD, err := ods.getOriginDatasetMetadataZipped(context.Background(), "aa-Dataset-1")
	require.NoError(t, err)

	od, err := ods.parseZippedOriginDatasetMetadata(context.Background(), "aa-Dataset-1", zippedOD)
	require.NoError(t, err)

	require.NotNil(t, od.Annotator)
	assert.Len(t, od.Annotator.Annotators, 1)
	require.NotNil(t, od.Ontology)
	assert.Equal(t, "o.json", od.Ontology.Ontologies[0].Files.File.Filename)
	require.NotNil(t, od.AnnotationTask)
	assert.True(t, od.AnnotationTask.AnnotationTasks[0].Files.Nil)
}

func TestSyncOriginDatasetMetadataStandard(t *testing.T) {
	database.RegisterDatabase(&stubDatabase{})

	for _, tc := range []struct {
		name                string
		metadataStandard    string
		imageFileAttributes string
		wantSkipped         bool
	}{
		{
			name:                "v2",
			metadataStandard:    "2.0.0",
			imageFileAttributes: `checksum="enc" unencrypted_checksum="abc"`,
		}, {
			name:                "v3",
			metadataStandard:    "3.0.0",
			imageFileAttributes: `unencrypted_checksum="abc"`,
		}, {
			name:                "v3_patch",
			metadataStandard:    "3.0.2",
			imageFileAttributes: `unencrypted_checksum="abc"`,
		}, {
			name:                "unsupported_v1",
			metadataStandard:    "1.0.0",
			imageFileAttributes: `checksum="enc" unencrypted_checksum="abc"`,
			wantSkipped:         true,
		}, {
			name:                "unsupported_v4",
			metadataStandard:    "4.0.0",
			imageFileAttributes: `unencrypted_checksum="abc"`,
			wantSkipped:         true,
		}, {
			name:                "v2_missing_unencrypted_checksum",
			metadataStandard:    "2.0.0",
			imageFileAttributes: `checksum="enc"`,
			wantSkipped:         true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupMetadataSubmitter(t, testOriginDatasetFiles(tc.metadataStandard, tc.imageFileAttributes))

			err := ods.syncOriginDataset(context.Background(), "aa-Dataset-1")
			if tc.wantSkipped {
				assert.NoError(t, err)

				return
			}
			assert.ErrorIs(t, err, errTransactionStarted)
		})
	}
}

func TestTriggerSync(t *testing.T) {
	t.Run("does_not_block_without_consumer_and_coalesces", func(t *testing.T) {
		s := &originDatasetSync{manualSyncChan: make(chan context.Context, 1)}

		done := make(chan struct{})
		go func() {
			s.triggerSync(context.Background())
			s.triggerSync(context.Background())
			s.triggerSync(context.Background())
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("triggerSync blocked")
		}
		assert.Len(t, s.manualSyncChan, 1)
	})

	t.Run("ignored_when_sync_in_progress", func(t *testing.T) {
		s := &originDatasetSync{manualSyncChan: make(chan context.Context, 1)}
		s.syncingInProgress.Store(true)

		s.triggerSync(context.Background())

		assert.Empty(t, s.manualSyncChan)
	})
}
