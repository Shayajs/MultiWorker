package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var errLowerScore = errors.New("niveaux plus bas")

type playerDB struct {
	sql *sql.DB
}

func openPlayerDB(dsn, dir string) (*playerDB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetConnMaxLifetime(5 * time.Minute)
	var last error
	for i := 0; i < 45; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		last = db.PingContext(ctx)
		cancel()
		if last == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if last != nil {
		db.Close()
		return nil, last
	}
	for _, query := range []string{schemaPlayerFile, schemaPlayerHistory} {
		if _, err := db.Exec(query); err != nil {
			db.Close()
			return nil, err
		}
	}
	store := &playerDB{sql: db}
	n, err := store.importDir(dir)
	if err != nil {
		db.Close()
		return nil, err
	}
	log.Printf("MariaDB prêt, %d fichiers importés", n)
	return store, nil
}

const schemaPlayerFile = `
CREATE TABLE IF NOT EXISTS player_file (
  path VARCHAR(512) NOT NULL PRIMARY KEY,
  body LONGBLOB NOT NULL,
  size BIGINT NOT NULL,
  unix_time BIGINT NOT NULL,
  sha CHAR(64) NOT NULL,
  score DOUBLE NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

const schemaPlayerHistory = `
CREATE TABLE IF NOT EXISTS player_file_history (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  path VARCHAR(512) NOT NULL,
  body LONGBLOB NOT NULL,
  size BIGINT NOT NULL,
  unix_time BIGINT NOT NULL,
  sha CHAR(64) NOT NULL,
  score DOUBLE NOT NULL DEFAULT 0,
  saved_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY path_saved (path, saved_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

func (s *playerDB) list() ([]fileItem, error) {
	rows, err := s.sql.Query(`SELECT path, size, unix_time, sha, score FROM player_file ORDER BY path`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []fileItem{}
	for rows.Next() {
		var item fileItem
		if err := rows.Scan(&item.Path, &item.Size, &item.Unix, &item.SHA, &item.Score); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *playerDB) read(rel string) ([]byte, int64, bool, error) {
	var body []byte
	var unix int64
	err := s.sql.QueryRow(`SELECT body, unix_time FROM player_file WHERE path=?`, rel).Scan(&body, &unix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	return body, unix, true, nil
}

func (s *playerDB) save(rel string, body []byte, unix int64) error {
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	score := 0.0
	if skillFile(rel) {
		score = skillScore(body)
	}
	tx, err := s.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var previous []byte
	var previousSHA string
	var previousUnix int64
	var previousScore float64
	err = tx.QueryRow(`SELECT body, unix_time, sha, score FROM player_file WHERE path=?`, rel).Scan(&previous, &previousUnix, &previousSHA, &previousScore)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if exists && previousSHA == sha {
		return nil
	}
	if exists {
		if _, err := tx.Exec(`INSERT INTO player_file_history (path, body, size, unix_time, sha, score) VALUES (?, ?, ?, ?, ?, ?)`,
			rel, previous, len(previous), previousUnix, previousSHA, previousScore); err != nil {
			return err
		}
		if skillFile(rel) && score+0.5 < previousScore {
			if err := tx.Commit(); err != nil {
				return err
			}
			return errLowerScore
		}
	}
	if exists {
		_, err = tx.Exec(`UPDATE player_file SET body=?, size=?, unix_time=?, sha=?, score=? WHERE path=?`,
			body, len(body), unix, sha, score, rel)
	} else {
		_, err = tx.Exec(`INSERT INTO player_file (path, body, size, unix_time, sha, score) VALUES (?, ?, ?, ?, ?, ?)`,
			rel, body, len(body), unix, sha, score)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *playerDB) importDir(dir string) (int, error) {
	if dir == "" {
		return 0, nil
	}
	n := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !shareablePluginData(rel) {
			return nil
		}
		var count int
		if err := s.sql.QueryRow(`SELECT COUNT(*) FROM player_file WHERE path=?`, rel).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if err := s.save(rel, body, info.ModTime().Unix()); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}
