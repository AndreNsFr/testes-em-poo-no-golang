package main


import (
	"fmt"
	"poo/pessoa"
)

func main(){

	nova_pessoa := pessoa.CriarPessoa("André",18,"198989898")

	nova_pessoa.AlterarIdade(nova_pessoa.Idade + 4)

	fmt.Println(nova_pessoa)

}