package main

import "fmt"

/*
RESPOSTAS DO DIAGNÓSTICO:
1. [ESCALABILIDADE] Conforme os pilares da alta performance, o sistema deve lidar com o seu crescimento de forma proporcional e/ou razoável,
suportando o aumento de carga juntamente ao seu desempenho, sendo notoriamente contraditória à falha A.
É evidenciado que o tempo de resposta para finalizar compras variou de 2 segundos para 45 segundos em sobrecarga, logo, a escalabilidade
do sistema compromete o seu desempenho e não abrange a demanda atual.
2. [CONFIABILIDADE] Também conforme os pilares da alta performance, a confiabilidade traz à tona sistemas consistentes, funcionais e seguros,
ainda que sob alta demanda. A exposição de dados sensíveis tratada, juntamente com uma falha grave no comportamento do sistema, compromete a sua
confiabilidade e a segurança do usuário durante a navegação.
3. [MANUTENIBILIDADE]A falha em questão evidencia diferentes pessoas atuando na manutenção do sistema, bem como a dificuldade de modificar,
testar e implantar alterações. Sendo assim, é um padrão notório e uma falha  de manutenibilidade do sistema.
*/
func main() {
	fmt.Println("Ambiente configurado e desafio analisado!")
}
