/*package main

import (
	"errors"
	"fmt"
)

type Storage interface {
	Save(key, value string) error
	Load(key string) (string, error)
}
type InMemoryStorage struct {
	data map[string]string
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		data: make(map[string]string),
	}
}
func (s *InMemoryStorage) Save(key, value string) error {
	s.data[key] = value
	return nil
}

func (s *InMemoryStorage) Load(key string) (string, error) {
	value, exists := s.data[key]
	if !exists {
		return "", errors.New("ключ не найден")
	}
	return value, nil
}

type FileStorage struct {
	filepath string
}

func NewFileStorage(path string) *FileStorage {
	return &FileStorage{filepath: path}
}

func (f *FileStorage) Save(key, value string) error {
	fmt.Printf("[файл %s] Сохраняю: %s = %s\n", f.filepath, key, value)
	return nil
}
func (f *FileStorage) Load(key string) (string, error) {
	return "заглушка для" + key, nil
}

func Run(s Storage) {
	fmt.Println("== начинаем работу с хранилишем ==")

	s.Save("name", "Anna")
	s.Save("city", "Tambov")

	if value, err := s.Load("name"); err == nil {
		fmt.Println("Uploading 'name':", value)

	}

	if _, err := s.Load("чего-то нет"); err != nil {
		fmt.Println("Error when uploading", err)
	}

	fmt.Println()
}

type Animal interface {
	Say() string
}

type Dog struct {
	Name string
}

func (d *Dog) Say() string {
	return "Гав Гав"
}
func main() {
	fmt.Println("1. Работа с памятью")
	memStorage := NewInMemoryStorage()
	Run(memStorage)

	fmt.Println("2. Работа с файлом")
	fileStorage := NewFileStorage("data.txt")
	Run(fileStorage)

	fmt.Println("\n3. Проблемы с NIL(важно):")

	var dog *Dog = nil
	var animal Animal = dog

	fmt.Println("animal == nil?", animal == nil)
	fmt.Println("Почему? Потому что animal имеет тип *Dog, даже если значение nil")

	var correct Animal = nil
	fmt.Println("correct == nil?", correct == nil)

	fmt.Println("\n: возвращай явно Nil, а не типизированный nil")
}*/
