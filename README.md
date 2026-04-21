# Desafio Multithreading - Busca de CEP Rápida 🚀

Este projeto é a solução para o desafio de Multithreading em Go. O objetivo do sistema é buscar o endereço correspondente a um CEP recebendo a resposta mais rápida entre duas APIs distintas, descartando a mais lenta e respeitando um limite de tempo (timeout).

## 🎯 Objetivo e Requisitos do Desafio

O sistema consome as seguintes APIs de consulta de CEP:
- [BrasilAPI](https://brasilapi.com.br/api/cep/v1/{cep})
- [ViaCEP](http://viacep.com.br/ws/{cep}/json/)

Os requisitos técnicos atendidos foram:
1. **Requisições Simultâneas:** O sistema faz requisições para as duas APIs ao mesmo tempo de forma paralela.
2. **Race Condition:** O sistema aceita a resposta da API que responder mais rápido e descarta a outra.
3. **Timeout:** O tempo limite de resposta é de **1 segundo**. Se nenhuma API responder nesse tempo, o sistema exibe um erro de timeout.

## 🛠️ Tecnologias Utilizadas

- **Linguagem:** Go (Golang)
- **Conceitos Aplicados:** 
  - Goroutines (para concorrência)
  - Channels (para comunicação entre goroutines)
  - `select` (para gerenciar o vencedor da corrida e o timeout)
  - `context` / `net/http` (para requisições HTTP seguras)

## 🚀 Como executar o projeto

### Pré-requisitos
Você precisa ter o [Go instalado](https://go.dev/doc/install) na sua máquina.

### Passos

1. Clone o repositório ou baixe os arquivos.
2. Abra o terminal na pasta do projeto.
3. Execute o comando abaixo passando o CEP que deseja buscar (você pode digitar com ou sem o traço):

```bash
go run main.go 01153000
```

Ou

```bash
go run main.go 01153-000
```