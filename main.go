package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type CEP struct {
	Cep     string
	Estado  string
	Cidade  string
	Bairro  string
	Rua     string
	Servico string
}

type ViaCEP struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
}

type BrasilAPI struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Help: go run main.go <CEP>")
		os.Exit(1)
	}

	cep := strings.ReplaceAll(strings.TrimSpace(os.Args[1]), "-", "")

	ch := make(chan CEP)

	go buscarCepBrasilApi(cep, ch)
	go buscarCepViaCep(cep, ch)

	select {
	case data := <-ch:
		formatarResposta(data)
	case <-time.After(time.Second):
		log.Fatal("Timeout: Nenhuma API respondeu dentro de 1 segundo.")
	}
}

func buscarCepBrasilApi(cep string, ch chan<- CEP) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	url := "https://brasilapi.com.br/api/cep/v1/" + cep
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		panic(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Formato de CEP inválido!")
	}

	var viaBrasil BrasilAPI
	json.NewDecoder(resp.Body).Decode(&viaBrasil)

	data := CEP{
		Cep:     viaBrasil.Cep,
		Estado:  viaBrasil.State,
		Cidade:  viaBrasil.City,
		Bairro:  viaBrasil.Neighborhood,
		Rua:     viaBrasil.Street,
		Servico: "BrasilAPI",
	}

	ch <- data
}

func buscarCepViaCep(cep string, ch chan<- CEP) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	url := "http://viacep.com.br/ws/" + cep + "/json/"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		panic(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Formato de CEP inválido!")
	}

	var viaCep ViaCEP
	json.NewDecoder(resp.Body).Decode(&viaCep)

	data := CEP{
		Cep:     viaCep.Cep,
		Estado:  viaCep.Uf,
		Cidade:  viaCep.Localidade,
		Bairro:  viaCep.Bairro,
		Rua:     viaCep.Logradouro,
		Servico: "ViaCEP",
	}

	ch <- data
}

func formatarResposta(dados CEP) {
	fmt.Fprintf(
		os.Stdout, "Cep: %s\nRua: %s\nBairro: %s\nCidade: %s\nEstado: %s\n\nEntregue por: %s",
		dados.Cep, dados.Rua, dados.Bairro, dados.Cidade, dados.Estado, dados.Servico,
	)
}
