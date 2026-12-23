package djonggo

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

// DBAdapter defines a pluggable database adapter interface so teams can bind
// SQL, SQLite, PostgreSQL, or custom drivers alongside DjongDB.
type DBAdapter interface {
	// Name returns the adapter identifier (e.g., "djongdb", "postgres").
	Name() string
	// Ping checks adapter connectivity.
	Ping(ctx context.Context) error
	// Close releases adapter resources.
	Close() error
}

// RegisterDB attaches a named database adapter to the App.
func (a *App) RegisterDB(name string, adapter DBAdapter) *App {
	a.mu.Lock()
	a.adapters[name] = adapter
	a.mu.Unlock()
	return a
}

// GetDB retrieves a previously registered database adapter by name.
func (a *App) GetDB(name string) (DBAdapter, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	ad, ok := a.adapters[name]
	return ad, ok
}

// DjongDB is a zero-dependency, concurrency-safe in-memory JSON document store
// with optional atomic file persistence.
type DjongDB struct {
	path string
	data map[string][]map[string]any
	seq  atomic.Uint64
	mu   sync.RWMutex
}

// NewDjongDB creates an in-memory DjongDB. When path is non-empty, existing
// JSON data is loaded from disk and subsequent writes persist atomically.
func NewDjongDB(path string) (*DjongDB, error) {
	db := &DjongDB{
		path: path,
		data: make(map[string][]map[string]any),
	}
	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, err
			}
		} else if len(raw) > 0 {
			if err := json.Unmarshal(raw, &db.data); err != nil {
				return nil, err
			}
		}
	}
	return db, nil
}

// Name implements DBAdapter.
func (db *DjongDB) Name() string { return "djongdb" }

// Ping implements DBAdapter.
func (db *DjongDB) Ping(_ context.Context) error { return nil }

// Close implements DBAdapter.
func (db *DjongDB) Close() error { return nil }

// cloneDoc returns a deep copy of doc via JSON round-tripping.
func cloneDoc(doc map[string]any) map[string]any {
	if doc == nil {
		return map[string]any{}
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		cp := make(map[string]any, len(doc))
		for k, v := range doc {
			cp[k] = v
		}
		return cp
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

// persistLocked atomically writes the database snapshot to disk. Caller must hold db.mu.
func (db *DjongDB) persistLocked() error {
	if db.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(db.path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(db.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := db.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, db.path)
}

// Insert adds a document to collection, generating an "id" if absent.
func (db *DjongDB) Insert(collection string, doc map[string]any) (map[string]any, error) {
	cp := cloneDoc(doc)
	if id, ok := cp["id"].(string); !ok || id == "" {
		cp["id"] = fmt.Sprintf("%s_%d", collection, db.seq.Add(1))
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	db.data[collection] = append(db.data[collection], cp)
	if err := db.persistLocked(); err != nil {
		return nil, err
	}
	return cloneDoc(cp), nil
}

// Find returns copies of all documents in collection matching filter (or all
// documents when filter is nil).
func (db *DjongDB) Find(collection string, filter func(map[string]any) bool) []map[string]any {
	db.mu.RLock()
	defer db.mu.RUnlock()
	rows := db.data[collection]
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		if filter == nil || filter(r) {
			out = append(out, cloneDoc(r))
		}
	}
	return out
}

// FindByID returns a copy of the document with the given ID.
func (db *DjongDB) FindByID(collection, id string) (map[string]any, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	for _, r := range db.data[collection] {
		if rid, _ := r["id"].(string); rid == id {
			return cloneDoc(r), true
		}
	}
	return nil, false
}

// Update merges patch into the document matching id and returns the updated copy.
func (db *DjongDB) Update(collection, id string, patch map[string]any) (map[string]any, bool, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows := db.data[collection]
	for i, r := range rows {
		if rid, _ := r["id"].(string); rid == id {
			for k, v := range patch {
				if k == "id" {
					continue
				}
				r[k] = v
			}
			rows[i] = r
			if err := db.persistLocked(); err != nil {
				return nil, true, err
			}
			return cloneDoc(r), true, nil
		}
	}
	return nil, false, nil
}

// Delete removes the document matching id from collection.
func (db *DjongDB) Delete(collection, id string) (bool, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows := db.data[collection]
	for i, r := range rows {
		if rid, _ := r["id"].(string); rid == id {
			db.data[collection] = append(rows[:i], rows[i+1:]...)
			if err := db.persistLocked(); err != nil {
				return true, err
			}
			return true, nil
		}
	}
	return false, nil
}

// Count returns the number of documents in collection.
func (db *DjongDB) Count(collection string) int {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return len(db.data[collection])
}

// Collections returns sorted collection names currently stored.
func (db *DjongDB) Collections() []string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	names := make([]string, 0, len(db.data))
	for k := range db.data {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}
