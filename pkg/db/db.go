package db

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	_ "modernc.org/sqlite"
)

// SQL-схема для создания таблицы scheduler.
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  date CHAR(8) NOT NULL DEFAULT "",
  comment TEXT,
  title VARCHAR,
  "repeat" VARCHAR
);

CREATE INDEX IF NOT EXISTS idx_scheduler ON scheduler(date);
`

// Глобальная переменная для хранения соединения sqlx.DB.
var dbConnection *sqlx.DB

// Init открывает файл БД dbFile, инициализирует глобальное соединение dbConnection
// и гарантирует существование схемы.
func Init(dbFile string) error {
	// Не будем полагаться на 'install' для создания схемы,
	// так как CREATE TABLE IF NOT EXISTS безопасен.
	// install := false
	// ... (логика Stat больше не нужна)

	// 1. Открываем базовое соединение *sql.DB с драйвером "sqlite"
	baseDB, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("open db %s: %w", dbFile, err)
	}

	// 2. Оборачиваем базовое соединение в *sqlx.DB
	d := sqlx.NewDb(baseDB, "sqlite")

	// Проверяем работоспособность соединения/файла
	if err := d.Ping(); err != nil {
		_ = d.Close()
		return fmt.Errorf("ping db %s: %w", dbFile, err)
	}

	// 3. ИСПРАВЛЕНИЕ: Всегда выполняем схему (CREATE TABLE IF NOT EXISTS),
	// чтобы гарантировать, что таблица существует, даже если файл уже был.
	if _, err := d.Exec(schema); err != nil {
		_ = d.Close()
		return fmt.Errorf("exec schema: %w", err)
	}

	// 4. Публикуем глобальное соединение dbConnection
	dbConnection = d
	return nil
}

// Close закрывает глобальную БД (если открыта).
func Close() error {
	if dbConnection == nil {
		return nil
	}
	err := dbConnection.Close()
	dbConnection = nil
	return err
}

// DB возвращает текущее соединение sqlx.DB.
func DB() *sqlx.DB {
	return dbConnection
}

// ClearTable удаляет все записи из таблицы scheduler.
func ClearTable() error {
	if dbConnection == nil {
		return fmt.Errorf("соединение с БД не инициализировано для очистки")
	}
	// Теперь эта команда не должна падать, так как таблица гарантированно существует.
	_, err := dbConnection.Exec(`DELETE FROM scheduler`)
	if err != nil {
		return fmt.Errorf("ошибка очистки таблицы scheduler: %w", err)
	}
	return nil
}
