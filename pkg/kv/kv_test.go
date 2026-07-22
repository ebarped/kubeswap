package kv

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func realisticKubeconfig(name string) []byte {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("apiVersion: v1\nkind: Config\nclusters:\n- cluster:\n    server: https://%s.example.com:6443\n    certificate-authority-data: %s\n  name: %s\n", name, strings.Repeat("A", 2048), name))
	sb.WriteString(fmt.Sprintf("contexts:\n- context:\n    cluster: %s\n    user: %s\n  name: %s\n", name, name, name))
	sb.WriteString(fmt.Sprintf("current-context: %s\nusers:\n- name: %s\n  user:\n    token: %s\n", name, name, strings.Repeat("B", 512)))
	return []byte(sb.String())
}

func setupDB(b *testing.B, n int) *DB {
	b.Helper()
	dir := b.TempDir()
	path := filepath.Join(dir, "bench.db")
	db, err := Open(path)
	if err != nil {
		b.Fatalf("failed to open db: %v", err)
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("kubeconfig-%d", i)
		if err := db.PutKubeconfig(key, realisticKubeconfig(key)); err != nil {
			b.Fatalf("failed to seed entry %d: %v", i, err)
		}
	}
	return db
}

// --- Open benchmarks ---

func BenchmarkOpen(b *testing.B) {
	for _, n := range []int{5, 10, 50} {
		b.Run(fmt.Sprintf("%d_entries", n), func(b *testing.B) {
			dir := b.TempDir()
			path := filepath.Join(dir, "bench.db")
			tmp, err := Open(path)
			if err != nil {
				b.Fatal(err)
			}
			for i := 0; i < n; i++ {
				key := fmt.Sprintf("kubeconfig-%d", i)
				if err := tmp.PutKubeconfig(key, realisticKubeconfig(key)); err != nil {
					b.Fatal(err)
				}
			}
			tmp.Close()

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				db, err := Open(path)
				if err != nil {
					b.Fatal(err)
				}
				db.Close()
			}
		})
	}
}

// --- PutKubeconfig benchmarks ---

func BenchmarkPutKubeconfig(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "bench.db")
	db, err := Open(path)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	value := realisticKubeconfig("bench")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("bench-%d", i)
		if err := db.PutKubeconfig(key, value); err != nil {
			b.Fatal(err)
		}
	}
}

// --- GetKubeconfig benchmarks ---

func BenchmarkGetKubeconfig(b *testing.B) {
	for _, n := range []int{5, 10, 50} {
		b.Run(fmt.Sprintf("%d_entries", n), func(b *testing.B) {
			db := setupDB(b, n)
			defer db.Close()

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				key := fmt.Sprintf("kubeconfig-%d", i%n)
				_, err := db.GetKubeconfig(key)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// --- GetAll benchmarks ---

func BenchmarkGetAll(b *testing.B) {
	for _, n := range []int{5, 10, 50} {
		b.Run(fmt.Sprintf("%d_entries", n), func(b *testing.B) {
			db := setupDB(b, n)
			defer db.Close()

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := db.GetAll()
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// --- IsEmpty benchmarks ---

func BenchmarkIsEmpty(b *testing.B) {
	b.Run("non_empty", func(b *testing.B) {
		db := setupDB(b, 10)
		defer db.Close()

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			db.IsEmpty()
		}
	})
	b.Run("empty", func(b *testing.B) {
		dir := b.TempDir()
		path := filepath.Join(dir, "bench.db")
		db, err := Open(path)
		if err != nil {
			b.Fatal(err)
		}
		defer db.Close()

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			db.IsEmpty()
		}
	})
}

// --- DeleteKubeconfig benchmarks ---

func BenchmarkDeleteKubeconfig(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "bench.db")
	db, err := Open(path)
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		key := fmt.Sprintf("del-%d", i)
		if err := db.PutKubeconfig(key, realisticKubeconfig(key)); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		if err := db.DeleteKubeconfig(key); err != nil {
			b.Fatal(err)
		}
	}
}

// --- PutBurst benchmarks (simulates import command) ---

func BenchmarkPutBurst(b *testing.B) {
	for _, n := range []int{5, 10, 50} {
		b.Run(fmt.Sprintf("%d_entries", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				dir := b.TempDir()
				path := filepath.Join(dir, "bench.db")
				db, err := Open(path)
				if err != nil {
					b.Fatal(err)
				}
				b.StartTimer()

				for j := 0; j < n; j++ {
					key := fmt.Sprintf("kubeconfig-%d", j)
					if err := db.PutKubeconfig(key, realisticKubeconfig(key)); err != nil {
						b.Fatal(err)
					}
				}
				db.Close()
			}
		})
	}
}
