package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// initDB инициализирует тестовую БД
func initTestDB(t *testing.T) *sql.DB {
	// Создаем временную БД для тестов
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)

	// Создаем таблицу
	_, err = db.Exec(`
		CREATE TABLE parcel (
			number INTEGER PRIMARY KEY AUTOINCREMENT,
			client INTEGER NOT NULL,
			status TEXT NOT NULL,
			address TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Обновляем ожидаемый номер посылки и сравниваем структуры целиком
	parcel.Number = id
	require.Equal(t, parcel, storedParcel)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	err = store.Delete(id)
	require.NoError(t, err)

	// проверьте, что посылку больше нельзя получить из БД
	_, err = store.Get(id)
	require.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Ожидаемая посылка с обновленным адресом
	expectedParcel := parcel
	expectedParcel.Number = id
	expectedParcel.Address = newAddress
	require.Equal(t, expectedParcel, storedParcel)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Ожидаемая посылка с обновленным статусом
	expectedParcel := parcel
	expectedParcel.Number = id
	expectedParcel.Status = ParcelStatusSent
	require.Equal(t, expectedParcel, storedParcel)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err)
		require.NotZero(t, id)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	// получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	require.NoError(t, err)
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	require.Equal(t, len(parcels), len(storedParcels))

	// check
	// Создаем мапу для сравнения без учета порядка
	storedParcelMap := make(map[int]Parcel, len(storedParcels))
	for _, parcel := range storedParcels {
		storedParcelMap[parcel.Number] = parcel
	}

	// Сравниваем две мапы - они должны быть одинаковыми
	require.Equal(t, parcelMap, storedParcelMap)
}

// TestSetAddressNonRegistered проверяет, что нельзя изменить адрес у не-зарегистрированной посылки
func TestSetAddressNonRegistered(t *testing.T) {
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)

	// change status to sent
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// try to change address - should fail
	newAddress := "new address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err) // Запрос выполнится, но ничего не изменит

	// check that address didn't change
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Ожидаемая посылка с оригинальным адресом
	expectedParcel := parcel
	expectedParcel.Number = id
	expectedParcel.Status = ParcelStatusSent
	require.Equal(t, expectedParcel, storedParcel)
}

// TestDeleteNonRegistered проверяет, что нельзя удалить не-зарегистрированную посылку
func TestDeleteNonRegistered(t *testing.T) {
	db := initTestDB(t)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)

	// change status to sent
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// try to delete - should fail
	err = store.Delete(id)
	require.NoError(t, err) // Запрос выполнится, но ничего не удалит

	// check that parcel still exists
	storedParcel, err := store.Get(id)
	require.NoError(t, err)

	// Ожидаемая посылка с обновленным статусом
	expectedParcel := parcel
	expectedParcel.Number = id
	expectedParcel.Status = ParcelStatusSent
	require.Equal(t, expectedParcel, storedParcel)
}
