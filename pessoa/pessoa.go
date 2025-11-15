package pessoa



type pessoa struct{
	Nome string
	Idade int64
	Cpf string
}


func CriarPessoa (Nome string, Idade int64, Cpf string) *pessoa{

	return &pessoa{
		Nome: Nome,
		Idade: Idade,
		Cpf: Cpf,
	}

}

func (objeto_pessoa *pessoa) AlterarIdade(idade int64) {
	
	objeto_pessoa.Idade = idade

}


