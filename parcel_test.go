package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	//"github.com/stretchr/testify/require"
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

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)

	assert.Equal(t, nil, err, "не добавилась посылка")
	assert.NotEqual(t, nil, id, "отсутствует ид")

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	get, err := store.Get(id)

	assert.Equal(t, nil, err, "не получена посылка")
	assert.Equal(t, parcel.Address, get.Address, "передан тестовый адрес %d, получен адрес %d", parcel.Address, get.Address)
	assert.Equal(t, parcel.Client, get.Client, "передан тестовый клиент %q, получен клиент %q", parcel.Client, get.Client)
	assert.Equal(t, parcel.Status, get.Status, "передан тестовый статус %q, получен статус %q", parcel.Status, get.Status)
	assert.Equal(t, parcel.CreatedAt, get.CreatedAt, "передан тестовое время %d, получено время %d", parcel.CreatedAt, get.CreatedAt)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	err = store.Delete(id)
	assert.Equal(t, nil, err, "не удалена посылка")
	// проверьте, что посылку больше нельзя получить из БД
	get, err = store.Get(id)
	//fmt.Println("get", get, err)
	assert.NotEqual(t, nil, err, "не удалена посылка, осталась в бд")

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)

	assert.Equal(t, nil, err, "не добавилась посылка")
	assert.NotEqual(t, nil, id, "отсутствует ид")

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	assert.Equal(t, nil, err, "не обновился адрес")
	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	get, err := store.Get(id)

	assert.Equal(t, newAddress, get.Address, "передан тестовый адрес %d, получен адрес %d", newAddress, get.Address)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()
	defer db.Close()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	assert.Equal(t, nil, err, "не добавилась посылка")
	assert.NotEqual(t, nil, id, "отсутствует ид")

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err = store.SetStatus(id, ParcelStatusSent)
	assert.Equal(t, nil, err, "не обновился статус")
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	get, err := store.Get(id)

	assert.Equal(t, ParcelStatusSent, get.Status, "передан тестовый статус %d, получен  %d", ParcelStatusSent, get.Status)

}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}
	defer db.Close()
	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		assert.Equal(t, nil, err, "не добавилась посылка")
		assert.NotEqual(t, nil, id, "отсутствует ид")
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id
		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}
	// get by client
	storedParcels, err := store.GetByClient(client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	assert.Equal(t, nil, err, "не получен список посылок по клиенту")
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	assert.Equal(t, len(parcels), len(storedParcels), "количество полученных посылок %d не совпадает с количеством добавленных %d", len(storedParcels), len(parcels))
	// check
	for _, par := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		assert.Equal(t, parcelMap[par.Number], par, "мапа полученных посылок не совпадает с мапой отправленных")
		// убедитесь, что значения полей полученных посылок заполнены верно
		assert.Equal(t, parcelMap[par.Number].Client, par.Client, "клиент полученных посылок не совпадает с мапой отправленных")
		assert.Equal(t, parcelMap[par.Number].Address, par.Address, "адрес полученных посылок не совпадает с мапой отправленных")
		assert.Equal(t, parcelMap[par.Number].CreatedAt, par.CreatedAt, "дата создания полученных посылок не совпадает с мапой отправленных")
		assert.Equal(t, parcelMap[par.Number].Number, par.Number, "номер полученных посылок не совпадает с мапой отправленных")
		assert.Equal(t, parcelMap[par.Number].Status, par.Status, "статус полученных посылок не совпадает с мапой отправленных")
	}
}
