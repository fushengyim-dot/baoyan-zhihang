package handler

import (
	"context"
	"encoding/json"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type replayCatalog struct{}

func (replayCatalog) SearchPublishedCatalog(context.Context, string, string, int) ([]repository.CatalogRecord, error) {
	return nil, nil
}

type replayEntry struct {
	id      string
	version int
}
type replayStore struct {
	*fakeN3
	mu           sync.Mutex
	entries      map[string]replayEntry
	profileReads int
}

func (s *replayStore) ReportByKey(_ context.Context, owner, key string) (string, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.entries[owner+":"+key]
	if !ok {
		return "", 0, repository.ErrNotFound
	}
	return v.id, v.version, nil
}
func (s *replayStore) LatestProfile(_ context.Context, _ string) (string, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.profileReads++
	return "profile-1", append([]byte(nil), s.profile...), nil
}
func (s *replayStore) SaveReport(_ context.Context, owner, _, key, _, id string, _, _ []byte) (string, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := owner + ":" + key
	if v, ok := s.entries[k]; ok {
		return v.id, v.version, nil
	}
	s.entries[k] = replayEntry{id, 1}
	return id, 1, nil
}
func TestReportReplayAfterProfileChange(t *testing.T) {
	s := &replayStore{fakeN3: &fakeN3{sessions: map[string]string{"one": "n3-student-1", "two": "n3-student-2"}, profile: []byte(`{"institution":"示例本科院校甲","grade":1,"major":"计算机","summary":"合成成绩区间A","experiences":[],"preferences":[]}`)}, entries: map[string]replayEntry{}}
	h := WithN3(nil, true, service.N3{Store: s, Catalog: replayCatalog{}})
	invoke := func(token, key string) (int, string) {
		r := httptest.NewRequest("POST", "/api/v1/location-reports", strings.NewReader(`{}`))
		r.Header.Set("Idempotency-Key", key)
		r.Header.Set("Cookie", "n3_session="+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var body struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return w.Code, body.Data.ID
	}
	code, first := invoke("one", "same")
	if code != 201 || first == "" {
		t.Fatalf("first=%d", code)
	}
	s.profile = []byte(`{"institution":"示例本科院校甲","grade":2,"major":"计算机","summary":"合成成绩区间A","experiences":[],"preferences":[]}`)
	code, second := invoke("one", "same")
	if code != 201 || second != first {
		t.Fatalf("replay=%d, equal=%v", code, second == first)
	}
	if s.profileReads != 1 {
		t.Fatalf("replay read updated profile %d times", s.profileReads)
	}
	code, other := invoke("two", "same")
	if code != 201 || other == first {
		t.Fatal("cross-student replay leaked")
	}
	code, fresh := invoke("one", "new")
	if code != 201 || fresh == first {
		t.Fatal("new key did not generate new report")
	}
}
