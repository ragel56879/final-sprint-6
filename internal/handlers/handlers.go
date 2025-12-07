package handlers

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func HtmlHandler(w http.ResponseWriter, r *http.Request) {
	// читаем файл
	data, err := os.ReadFile("index.html")
	if err != nil {
		log.Fatal(err)
	}
	w.Write(data)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "ошибка парсинга формы", http.StatusInternalServerError)
	}

	// получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// читаем данные из файла
	data, err := io.ReadAll(file)

	if err != nil {
		http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	// передаем данные в функцию service для конвертации
	convertData := service.Convert(string(data))

	// создаем имя файла и добавляем расширение
	ext := filepath.Ext(header.Filename)
	fileName := time.Now().UTC().Format("02012006_150405") + ext

	// создаем локальный файл
	localFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, "ошибка при создании файла"+err.Error(), http.StatusInternalServerError)
		return
	}
	defer localFile.Close()

	// записываем в локальный файл convertData
	_, err = localFile.WriteString(convertData)
	if err != nil {
		http.Error(w, "ошибка записи в локальный файл"+err.Error(), http.StatusInternalServerError)
		return
	}
	if len(convertData) == 0 {
		http.Error(w, "результат пустой", http.StatusInternalServerError)
		return
	}
	// возвращаем конвертируемую строку клиенту
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(convertData))
}
