package kvstore

import (
	"strconv"
	"testing"
)

const benchmarkKeyCount = 1024

func benchmarkKeys(count int) []string {
	keys := make([]string, count)
	for i := range keys {
		keys[i] = "benchmark-key-" + strconv.Itoa(i)
	}
	return keys
}

func benchmarkPopulatedStore(b *testing.B, count int) (Store, []string) {
	b.Helper()
	keys := benchmarkKeys(count)
	store := NewKVStore(count)
	for _, key := range keys {
		if err := store.Add(key, key); err != nil {
			b.Fatal(err)
		}
	}
	return store, keys
}

// BenchmarkStoreSet measures inserting unique keys into a store.
func BenchmarkStoreSet(b *testing.B) {
	store := NewKVStore(b.N)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		key := "benchmark-set-" + strconv.Itoa(i)
		if err := store.Add(key, i); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkStoreGet measures successful lookups in a populated store.
func BenchmarkStoreGet(b *testing.B) {
	store, keys := benchmarkPopulatedStore(b, benchmarkKeyCount)
	b.ReportAllocs()

	for i := 0; b.Loop(); i++ {
		if _, ok := store.Get(keys[i%len(keys)]); !ok {
			b.Fatal("expected benchmark key to exist")
		}
	}
}

// BenchmarkStoreExists measures successful existence checks in a populated store.
func BenchmarkStoreExists(b *testing.B) {
	store, keys := benchmarkPopulatedStore(b, benchmarkKeyCount)
	b.ReportAllocs()

	for i := 0; b.Loop(); i++ {
		if !store.Exists(keys[i%len(keys)]) {
			b.Fatal("expected benchmark key to exist")
		}
	}
}

// BenchmarkStoreDelete measures deleting and reinserting keys.
func BenchmarkStoreDelete(b *testing.B) {
	store, keys := benchmarkPopulatedStore(b, benchmarkKeyCount)
	b.ReportAllocs()

	for i := 0; b.Loop(); i++ {
		key := keys[i%len(keys)]
		if err := store.Remove(key); err != nil {
			b.Fatal(err)
		}
		if err := store.Add(key, key); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkStoreMixed measures a deterministic mix of reads, writes, updates, and deletes.
func BenchmarkStoreMixed(b *testing.B) {
	store, keys := benchmarkPopulatedStore(b, benchmarkKeyCount)
	b.ReportAllocs()

	for i := 0; b.Loop(); i++ {
		key := keys[i%len(keys)]
		switch i % 5 {
		case 0:
			if _, ok := store.Get(key); !ok {
				b.Fatal("expected benchmark key to exist")
			}
		case 1:
			if !store.Exists(key) {
				b.Fatal("expected benchmark key to exist")
			}
		case 2:
			if err := store.Update(key, i); err != nil {
				b.Fatal(err)
			}
		case 3:
			if err := store.Remove(key); err != nil {
				b.Fatal(err)
			}
			if err := store.Add(key, i); err != nil {
				b.Fatal(err)
			}
		case 4:
			if err := store.Update(key, i); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func benchSet(i int, s Store, b *testing.B) {

	words, err := findCollisions(10, i)
	if err != nil {
		b.Fatalf("[ERROR]: can't make the word list")
	}

	newWords := []string{}
	for idx, wd := range words {
		newWord := wd + strconv.Itoa(idx)
		newWords = append(newWords, newWord)
	}

	for i := 0; i < b.N; i++ {
		for _, wf := range newWords {
			s.Add(wf, reverse(wf))
		}
	}
}

// func Benchmark_SetBench(b *testing.B) {

// 	s := NewKVStore(10)

// 	for i := 0; i < b.N; i++ {
// 		benchSet(10, s, b)
// 		benchSet(20, s, b)
// 		benchSet(40, s, b)
// 	}
// }

func BenchmarkSet1(b *testing.B) {
	s := NewKVStore(10)
	benchSet(1, s, b)
}
func BenchmarkSet2(b *testing.B) {
	s := NewKVStore(10)
	benchSet(2, s, b)
}
func BenchmarkSet3(b *testing.B) {
	s := NewKVStore(10)
	benchSet(3, s, b)
}
func BenchmarkSet10(b *testing.B) {
	s := NewKVStore(10)
	benchSet(10, s, b)
}
func BenchmarkSet20(b *testing.B) {
	s := NewKVStore(10)
	benchSet(20, s, b)
}
func BenchmarkSet40(b *testing.B) {
	s := NewKVStore(10)
	benchSet(40, s, b)
}
