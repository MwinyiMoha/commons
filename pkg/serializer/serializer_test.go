package serializer

import (
	"errors"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type source struct {
	Name  string
	Count int
	ID    int
}

type dest struct {
	Name  string
	Count int
	ID    string
}

type initialismSource struct {
	ID          string
	WorkspaceID string
	AppID       string
	URL         string
	APIKey      string
	SMSURL      string
}

type protoStyleInitialismDest struct {
	Id          string
	WorkspaceId string
	AppId       string
	Url         string
	ApiKey      string
	SmsUrl      string
}

type protoStyleInitialismSource struct {
	Id          string
	WorkspaceId string
	AppId       string
	Url         string
	ApiKey      string
	SmsUrl      string
}

type internalInitialismDest struct {
	ID          string
	WorkspaceID string
	AppID       string
	URL         string
	APIKey      string
	SMSURL      string
}

type semanticRenameSource struct {
	ObjectKey string
}

type semanticRenameDest struct {
	StorageKey string
}

func TestSerializerBuildOptionExplicitlyDisablesCaseSensitiveMatching(t *testing.T) {
	source, err := os.ReadFile("serializer.go")
	require.NoError(t, err)
	assert.Contains(t, string(source), "CaseSensitive: false", "serializer should make case-insensitive copier matching explicit")
}

func TestSerializeReturnsNilForNilSource(t *testing.T) {
	s := New()

	got, err := Serialize[source, dest](s, nil)
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestSerializeCopiesInternalInitialismsToProtoStyleCasing(t *testing.T) {
	s := New()
	src := &initialismSource{
		ID:          "id-1",
		WorkspaceID: "workspace-1",
		AppID:       "app-1",
		URL:         "https://example.test/file",
		APIKey:      "api-key",
		SMSURL:      "https://sms.example.test/callback",
	}

	got, err := Serialize[initialismSource, protoStyleInitialismDest](s, src)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "id-1", got.Id)
	assert.Equal(t, "workspace-1", got.WorkspaceId)
	assert.Equal(t, "app-1", got.AppId)
	assert.Equal(t, "https://example.test/file", got.Url)
	assert.Equal(t, "api-key", got.ApiKey)
	assert.Equal(t, "https://sms.example.test/callback", got.SmsUrl)
}

func TestSerializeCopiesProtoStyleCasingToInternalInitialisms(t *testing.T) {
	s := New()
	src := &protoStyleInitialismSource{
		Id:          "id-1",
		WorkspaceId: "workspace-1",
		AppId:       "app-1",
		Url:         "https://example.test/file",
		ApiKey:      "api-key",
		SmsUrl:      "https://sms.example.test/callback",
	}

	got, err := Serialize[protoStyleInitialismSource, internalInitialismDest](s, src)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "id-1", got.ID)
	assert.Equal(t, "workspace-1", got.WorkspaceID)
	assert.Equal(t, "app-1", got.AppID)
	assert.Equal(t, "https://example.test/file", got.URL)
	assert.Equal(t, "api-key", got.APIKey)
	assert.Equal(t, "https://sms.example.test/callback", got.SMSURL)
}

func TestSerializeDoesNotTreatSemanticRenamesAsCaseDifferences(t *testing.T) {
	s := New()
	src := &semanticRenameSource{ObjectKey: "objects/logo.png"}

	got, err := Serialize[semanticRenameSource, semanticRenameDest](s, src)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Empty(t, got.StorageKey, "case-insensitive matching should not map semantic renames like ObjectKey to StorageKey")
}

func TestSerializeAppliesExplicitConverter(t *testing.T) {
	s := New()
	s.RegisterConverter(int(0), "", func(src any) (any, error) {
		v, ok := src.(int)
		if !ok {
			return nil, errors.New("invalid int")
		}
		return strconv.Itoa(v), nil
	})

	src := &source{Name: "alpha", Count: 3, ID: 42}

	got, err := Serialize[source, dest](s, src)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "alpha", got.Name)
	assert.Equal(t, 3, got.Count)
	assert.Equal(t, "42", got.ID)
}

func TestSerializeWrapsConverterFailure(t *testing.T) {
	s := New()
	s.RegisterConverter(int(0), "", func(_ any) (any, error) {
		return nil, errors.New("boom")
	})

	src := &source{Name: "alpha", Count: 3, ID: 42}

	got, err := Serialize[source, dest](s, src)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.Contains(t, err.Error(), "unable to serialize object")
	assert.Contains(t, err.Error(), "boom")
}

func TestSerializeSliceReturnsEmptySliceForEmptyInput(t *testing.T) {
	s := New()
	got, err := SerializeSlice[source, dest](s, []*source{})
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestSerializeSlicePreservesOrderAndNilEntries(t *testing.T) {
	s := New()
	s.RegisterConverter(int(0), "", func(src any) (any, error) {
		v, ok := src.(int)
		if !ok {
			return nil, errors.New("invalid int")
		}
		return strconv.Itoa(v), nil
	})

	in := []*source{
		{Name: "first", Count: 1, ID: 10},
		nil,
		{Name: "third", Count: 3, ID: 30},
	}

	got, err := SerializeSlice[source, dest](s, in)
	require.NoError(t, err)
	require.Len(t, got, 3)
	require.NotNil(t, got[0])
	assert.Nil(t, got[1])
	require.NotNil(t, got[2])

	assert.Equal(t, "first", got[0].Name)
	assert.Equal(t, "10", got[0].ID)
	assert.Equal(t, "third", got[2].Name)
	assert.Equal(t, "30", got[2].ID)
}

func TestSerializeSliceWrapsErrorWithItemIndex(t *testing.T) {
	s := New()
	s.RegisterConverter(int(0), "", func(src any) (any, error) {
		v, ok := src.(int)
		if !ok {
			return nil, errors.New("invalid int")
		}
		if v == 99 {
			return nil, errors.New("bad id")
		}
		return strconv.Itoa(v), nil
	})

	in := []*source{
		{Name: "ok", Count: 1, ID: 10},
		{Name: "bad", Count: 2, ID: 99},
	}

	got, err := SerializeSlice[source, dest](s, in)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.Contains(t, err.Error(), "failed to serialize slice item 1")
	assert.Contains(t, err.Error(), "bad id")
}

func TestSerializerConcurrentRegisterAndSerialize(t *testing.T) {
	s := New()
	const workers = 12
	const iterations = 100

	var wg sync.WaitGroup
	errCh := make(chan error, workers*iterations)

	for i := 0; i < workers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				s.RegisterConverter(int(0), "", func(src any) (any, error) {
					v, ok := src.(int)
					if !ok {
						return nil, errors.New("invalid int")
					}
					return strconv.Itoa(v), nil
				})

				input := &source{
					Name:  "worker",
					Count: j,
					ID:    i*iterations + j,
				}

				out, err := Serialize[source, dest](s, input)
				if err != nil {
					errCh <- err
					continue
				}
				if out == nil || out.ID == "" {
					errCh <- errors.New("missing serialized id")
				}
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		require.NoError(t, err)
	}
}
