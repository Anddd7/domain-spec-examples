package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	bolt "go.etcd.io/bbolt"
)

var (
	errAlreadyRegistered = errors.New("already-registered")
	membersBucket        = []byte("memberships")
)

type MembershipRepository struct {
	db *bolt.DB
}

func NewMembershipRepository(path string) (*MembershipRepository, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := bolt.Open(path, 0o600, nil)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		_, createErr := tx.CreateBucketIfNotExists(membersBucket)
		return createErr
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("init bucket: %w", err)
	}

	return &MembershipRepository{db: db}, nil
}

func (r *MembershipRepository) Close() error {
	return r.db.Close()
}

func membershipKey(tenantID, memberID string) []byte {
	return []byte(tenantID + ":" + memberID)
}

func (r *MembershipRepository) Register(tenantID, memberID string) error {
	return r.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(membersBucket)
		key := membershipKey(tenantID, memberID)
		if b.Get(key) != nil {
			return errAlreadyRegistered
		}
		return b.Put(key, []byte("1"))
	})
}

func (r *MembershipRepository) IsRegistered(tenantID, memberID string) (bool, error) {
	var ok bool
	err := r.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(membersBucket)
		ok = b.Get(membershipKey(tenantID, memberID)) != nil
		return nil
	})
	return ok, err
}
