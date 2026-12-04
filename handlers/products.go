package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"test/data"
)

type Products struct {
	l *log.Logger
}

func NewProducts(l *log.Logger) *Products {
	return &Products{l}
}

func (p *Products) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		p.GetProducts(rw, r)
		return
	}
	if r.Method == http.MethodPost {
		product := &data.Product{}
		d, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(rw, "Unable to read product", http.StatusInternalServerError)
		}
		if err := json.Unmarshal(d, product); err != nil {
			http.Error(rw, "Unable to unmarshal product", http.StatusInternalServerError)
		}
		data.ProductList = append(data.ProductList, product)
		p.l.Println(*data.ProductList[len(data.ProductList)-1])
	}

	rw.WriteHeader(http.StatusMethodNotAllowed)
}

func (p *Products) GetProducts(rw http.ResponseWriter, r *http.Request) {
	lp := data.GetProducts()
	err := lp.ToJSON(rw)
	if err != nil {
		http.Error(rw, "Error on marshal json products", http.StatusInternalServerError)
	}
}
