package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type memoryItemRepository struct {
	items  map[int64]Item
	nextID int64
}

func newMemoryItemRepository() *memoryItemRepository {
	return &memoryItemRepository{
		items:  make(map[int64]Item),
		nextID: 1,
	}
}

func (repo *memoryItemRepository) list(context.Context) ([]Item, error) {
	items := make([]Item, 0, len(repo.items))
	for _, item := range repo.items {
		items = append(items, item)
	}
	return items, nil
}

func (repo *memoryItemRepository) create(_ context.Context, title string) (Item, error) {
	item := Item{ID: repo.nextID, Title: title}
	repo.items[item.ID] = item
	repo.nextID++
	return item, nil
}

func (repo *memoryItemRepository) get(_ context.Context, id int64) (Item, error) {
	item, exists := repo.items[id]
	if !exists {
		return Item{}, errItemNotFound
	}
	return item, nil
}

func (repo *memoryItemRepository) update(_ context.Context, id int64, title string) (Item, error) {
	if _, exists := repo.items[id]; !exists {
		return Item{}, errItemNotFound
	}
	item := Item{ID: id, Title: title}
	repo.items[id] = item
	return item, nil
}

func (repo *memoryItemRepository) delete(_ context.Context, id int64) error {
	if _, exists := repo.items[id]; !exists {
		return errItemNotFound
	}
	delete(repo.items, id)
	return nil
}

func TestItemCRUD(t *testing.T) {
	server := httptest.NewServer(newItemHandler(newMemoryItemRepository()).routes())
	defer server.Close()

	createResponse := sendRequest(t, server.Client(), http.MethodPost, server.URL+"/items", `{"title":"Learn Go"}`)
	if createResponse.StatusCode != http.StatusCreated {
		t.Fatalf("POST /items status = %d, want %d", createResponse.StatusCode, http.StatusCreated)
	}
	var created Item
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("decode created item: %v", err)
	}
	createResponse.Body.Close()
	if created.ID != 1 || created.Title != "Learn Go" {
		t.Fatalf("created item = %+v, want ID 1 and title Learn Go", created)
	}

	getResponse := sendRequest(t, server.Client(), http.MethodGet, server.URL+"/items/1", "")
	if getResponse.StatusCode != http.StatusOK {
		t.Fatalf("GET /items/1 status = %d, want %d", getResponse.StatusCode, http.StatusOK)
	}
	getResponse.Body.Close()

	updateResponse := sendRequest(t, server.Client(), http.MethodPut, server.URL+"/items/1", `{"title":"Build a Go API"}`)
	if updateResponse.StatusCode != http.StatusOK {
		t.Fatalf("PUT /items/1 status = %d, want %d", updateResponse.StatusCode, http.StatusOK)
	}
	var updated Item
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated item: %v", err)
	}
	updateResponse.Body.Close()
	if updated.Title != "Build a Go API" {
		t.Fatalf("updated title = %q, want %q", updated.Title, "Build a Go API")
	}

	deleteResponse := sendRequest(t, server.Client(), http.MethodDelete, server.URL+"/items/1", "")
	if deleteResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /items/1 status = %d, want %d", deleteResponse.StatusCode, http.StatusNoContent)
	}
	deleteResponse.Body.Close()

	missingResponse := sendRequest(t, server.Client(), http.MethodGet, server.URL+"/items/1", "")
	if missingResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("GET deleted item status = %d, want %d", missingResponse.StatusCode, http.StatusNotFound)
	}
	missingResponse.Body.Close()
}

func TestCreateItemRejectsBlankTitle(t *testing.T) {
	server := httptest.NewServer(newItemHandler(newMemoryItemRepository()).routes())
	defer server.Close()

	response := sendRequest(t, server.Client(), http.MethodPost, server.URL+"/items", `{"title":"   "}`)
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST /items status = %d, want %d", response.StatusCode, http.StatusBadRequest)
	}
}

func sendRequest(t *testing.T, client *http.Client, method, url, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	return response
}
