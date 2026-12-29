package main

import (
	"estoque/internal/models"
	"estoque/internal/services"
	"fmt"
)

func main() {
	estoque := services.NewEstoque()
	itens := []models.Item{
		{ID: 1, Name: "Fone", Quantity: 5, Price: 100},
		{ID: 2, Name: "Mouse", Quantity: 2, Price: 80},
		{ID: 3, Name: "Monitor", Quantity: 5, Price: 350},
	}

	for _, item := range itens {
		err := estoque.AddItem(item, "Rafael")
		if err != nil {
			fmt.Println(err)
			continue
		}
	}

	for _, item := range estoque.ListItems() {
		fmt.Printf("\nID: %d | Item: %s | Quantidade: %d | Preço: %2.f", item.ID, item.Name, item.Quantity, item.Price)
	}

	fmt.Println("\nValor total do estoque: R$", estoque.CalculateTotalCost())

	// logs := estoque.ViewAuditLog()

	// for _, log := range logs {
	// 	fmt.Printf("\n[%s] Açao: %s - Usuário: %s - Item ID: %d - Quantidade: %d - Motivo: %s", log.Timestamp.Format("01/02 15:04:05"), log.Action, log.User, log.ItemID, log.Quantity, log.Reason)
	// }

	// itemBy, err := services.FindBy(itens, func(item models.Item) bool {
	// 	return item.Quantity > 1 && item.Quantity < 5
	// })
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println("Item encontrado: ", itemBy)

	alura := services.Fornecedor{
		CNPJ:    "123456",
		Contato: "11997876545",
		Cidade:  "Gururu",
	}

	fmt.Println(alura.GetInfo())

	if alura.VerificarDisponibilidade(10, 15) {
		fmt.Println("Possui disponibilidade")
	} else {
		fmt.Println("Nao possui disponibilidade")
	}
}
