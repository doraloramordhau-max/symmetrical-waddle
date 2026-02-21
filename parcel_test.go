package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/stretchr/testify/require"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)

	require.NoError(t, db.Ping())
	return db
}

func TestAddGetDelete(t *testing.T) {

	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	parcel.Number = id

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel.Number, got.Number)
	require.Equal(t, parcel.Client, got.Client)
	require.Equal(t, parcel.Status, got.Status)
	require.Equal(t, parcel.Address, got.Address)
	require.Equal(t, parcel.CreatedAt, got.CreatedAt)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.Error(t, err)
	require.Equal(t, sql.ErrNoRows, err)
}

func TestSetAddress(t *testing.T) {

	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)

	require.NoError(t, store.Delete(id))
}

func TestSetStatus(t *testing.T) {

	db := openTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)

	require.NoError(t, store.SetStatus(id, ParcelStatusRegistered))
	require.NoError(t, store.Delete(id))
}

func TestGetByClient(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	ids := make([]int, 0, len(parcels))
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id

		parcelMap[id] = parcels[i]
		ids = append(ids, id)
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)

	found := 0
	for _, sp := range storedParcels {
		want, ok := parcelMap[sp.Number]
		if !ok {
			continue
		}
		found++
		require.Equal(t, want.Number, sp.Number)
		require.Equal(t, want.Client, sp.Client)
		require.Equal(t, want.Status, sp.Status)
		require.Equal(t, want.Address, sp.Address)
		require.Equal(t, want.CreatedAt, sp.CreatedAt)
	}
	require.Equal(t, len(parcels), found)

	for _, id := range ids {
		require.NoError(t, store.Delete(id))
	}
}
