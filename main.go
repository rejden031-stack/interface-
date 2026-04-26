package main

import (
	"fmt"
)

type Storage interface { // Мы создаем набор правил
	Save(key string, value string) error // Любой тип, котороый хочет быть Storage должен уметь Сохранять, принимать ключ и значение, возвращать ошибку или нил
	Load(key string) (string, error)     // Тут тип должен уметь загружать ключ по значению, принимать ключ, возвращать стринг и ошибку
}

type MemoryStorage struct { // создаем новый тип (структуру)
	data map[string]string // поле дата, мап со строковыми значениями
}

func (m *MemoryStorage) Save(key string, value string) error { // создаем функцию Save m = объект MemoryStorage
	m.data[key] = value // берем карту дата, кладем туда значение ключ
	return nil          // ошибка отсутствует, возвращаем "ок"
}

func (m *MemoryStorage) Load(key string) (string, error) { // принимает ключ, возвращает значение и ошибку
	val, ok := m.data[key] // достаем значение из мапа, вал - значение, ок - тру/фолс (нашли или нет)
	if !ok {               // пишем условие
		return "", fmt.Errorf("нет такого ключа") // если не нашли, то возвращаем пустую строку и ошибку "нет такого ключа"
	}
	return val, nil // если нашли, возвращаем значение, ошибки нет
}

type FileStorage struct {
	data map[string]string
}

func (f *FileStorage) Save(key string, value string) error {
	f.data[key] = value
	return nil
}

func (f *FileStorage) Load(key string) (string, error) {
	return f.data[key], nil
}

func PrintValue(s Storage, key string) { // функция примиает любой storage и ключ
	val, _ := s.Load(key) // вал - значение, _ - игнорирование ошибки
	fmt.Println(val)      // вывод значения в консоль
}
func main() {
	mem := &MemoryStorage{data: make(map[string]string)} // создаем пустую коробку для данных
	file := &FileStorage{data: make(map[string]string)}  // создаем пустую коробку для данных

	mem.Save("name", "Stive") // ключ=имя, значение = Стив
	file.Save("name", "Bob")  // ключ=имя, значение = Боб

	PrintValue(mem, "name")   //передаем Storage в функцию, просто используем интерфейс
	PrintValue(file, "name ") //передаем Storage в функцию, просто используем интерфейс
	fmt.Println("test change11")
}
