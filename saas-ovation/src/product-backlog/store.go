package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

var (
	productsBucket = []byte("products")
	itemsBucket    = []byte("backlog_items")
	sprintsBucket  = []byte("sprints")
	tasksBucket    = []byte("tasks")
)

type BacklogRepository struct {
	db *bolt.DB
}

func NewBacklogRepository(path string) (*BacklogRepository, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}
	db, err := bolt.Open(path, 0o600, nil)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		for _, bucket := range [][]byte{productsBucket, itemsBucket, sprintsBucket, tasksBucket} {
			if _, createErr := tx.CreateBucketIfNotExists(bucket); createErr != nil {
				return createErr
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return &BacklogRepository{db: db}, nil
}

func (r *BacklogRepository) Close() error { return r.db.Close() }

func (r *BacklogRepository) PutProduct(p Product) error {
	return putJSON(r.db, productsBucket, p.ProductID, p)
}

func (r *BacklogRepository) GetProduct(id string) (Product, bool, error) {
	var p Product
	ok, err := getJSON(r.db, productsBucket, id, &p)
	return p, ok, err
}

func (r *BacklogRepository) PutItem(item BacklogItem) error {
	return putJSON(r.db, itemsBucket, item.BacklogItemID, item)
}

func (r *BacklogRepository) GetItem(id string) (BacklogItem, bool, error) {
	var item BacklogItem
	ok, err := getJSON(r.db, itemsBucket, id, &item)
	return item, ok, err
}

func (r *BacklogRepository) PutSprint(s Sprint) error {
	return putJSON(r.db, sprintsBucket, s.SprintID, s)
}

func (r *BacklogRepository) GetSprint(id string) (Sprint, bool, error) {
	var s Sprint
	ok, err := getJSON(r.db, sprintsBucket, id, &s)
	return s, ok, err
}

func (r *BacklogRepository) PutTask(task Task) error {
	return putJSON(r.db, tasksBucket, task.TaskID, task)
}

func (r *BacklogRepository) GetTask(id string) (Task, bool, error) {
	var task Task
	ok, err := getJSON(r.db, tasksBucket, id, &task)
	return task, ok, err
}

func (r *BacklogRepository) ListTasksByBacklogItem(backlogItemID string) ([]Task, error) {
	tasks := make([]Task, 0)
	err := r.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(tasksBucket)
		return bucket.ForEach(func(_, value []byte) error {
			var task Task
			if err := json.Unmarshal(value, &task); err != nil {
				return err
			}
			if task.BacklogItemID == backlogItemID {
				tasks = append(tasks, task)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func putJSON(db *bolt.DB, bucket []byte, key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucket).Put([]byte(key), data)
	})
}

func getJSON(db *bolt.DB, bucket []byte, key string, target any) (bool, error) {
	var data []byte
	err := db.View(func(tx *bolt.Tx) error {
		value := tx.Bucket(bucket).Get([]byte(key))
		if value == nil {
			return nil
		}
		data = append([]byte(nil), value...)
		return nil
	})
	if err != nil {
		return false, err
	}
	if data == nil {
		return false, nil
	}
	if err := json.Unmarshal(data, target); err != nil {
		return false, err
	}
	return true, nil
}
