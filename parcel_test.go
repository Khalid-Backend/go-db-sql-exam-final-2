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

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sql", "tracker.db") // настройте подключение к БД
	if err != nil {
		return
	}
	defer db.Close()
	parcel := getTestParcel()
	stick := ParcelStore{}
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	row, err := stick.Add(parcel)
	require.Nil(t, err)
	require.NotNil(t, row)
	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	res, err := stick.Get(row)
	require.Nil(t, err)
	require.NotNil(t, res)
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = stick.Delete(row)
	require.Nil(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.Nil(t, err)
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	mail := 2
	res, err := db.Exec("INSERT INTO parcel (number) VALUES (:number)", sql.Named("number", mail))
	require.Nil(t, err)
	id, err := res.LastInsertId()
	require.Nil(t, err)
	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	_, err = db.Exec("UPDATE parcel SET address = :address WHERE id = :id", sql.Named("address", newAddress), sql.Named("id", id))
	require.Nil(t, err)
	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	var address string
	row, err := db.Query("SELECT address FROM parcel WHERE id = :id", sql.Named("id", id))
	require.Nil(t, err)
	err = row.Scan(&address)
	require.Nil(t, err)
	require.Equal(t, newAddress, address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.Nil(t, err)
	defer db.Close()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	mail := 1
	add, err := db.Exec("INSERT INTO parcel (number) VALUES (:mail)", sql.Named("mail", mail))
	require.Nil(t, err)
	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	ID, err := add.LastInsertId()
	require.Nil(t, err)
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	var status string
	row, err := db.Query("SELECT status FROM parcel WHERE id = ?", ID)
	require.Nil(t, err)
	err = row.Scan(&status)
	require.Nil(t, err)
	require.Equal(t, ParcelStatusDelivered, status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.Nil(t, err)
	defer db.Close()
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
		res, err := db.Exec("INSERT INTO parcels (client) VALUES (:client)", sql.Named("client", parcels[i].Client)) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.Nil(t, err)
		// обновляем идентификатор добавленной у посылки
		id, err := res.LastInsertId()
		require.Nil(t, err)
		parcels[i].Number = int(id)
		require.Nil(t, err)
		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[int(id)] = parcels[i]
	}

	// get by client
	rows, err := db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client)) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	require.Nil(t, err)
	defer rows.Close()
	storedParcels := make([]string, 0)
	for rows.Next() {
		var a Parcel
		err := rows.Scan(&a.Number, &a.Client, &a.Status, &a.Address, &a.CreatedAt)
		require.Nil(t, err)
	}
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	require.Equal(t, len(storedParcels), len(parcelMap))
	// check

	for _, parcel := range storedParcels {
		var b Parcel
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		excepted := parcelMap[b.Number]
		require.Equal(t, excepted, parcel)
	}
}
