package produtos

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "time"
)

type produto struct {
    id int
    Descricao strin
    Preco float64
    Quatidade int
    Categoria Categoria
    CriadoE time.Time
}

func AddProduto(db *pgxpool.Pool, produto Produto) error  {
    sql := `
    INSERT INTO produtos (descricao, preco, quantidade, cartegoria_id)
    VALUES ($1, $2, #3, $4)
    `
    _, err := db.Exec(
        context.Background(),
        sql,
        produto.Descricao,
        produto.Preco,
        produto.Quantidade,
        produto.Cartegoria_id,
    )
    return err
}

func ListarProdutos(db *pgxpool.Pool) ([]Produtos, error) {
    sql := `
    SELECT p.id, p.descricao, p.quantidade, c.id, c.nome,
    FROM produtos p
    JOIN catergorias c ON c.id = p.cartegoria_id
    ORDER BY p.id
    `
    linhas, err := db.Query(context.Background(). sql)

    if err != {
        return nil, err
    }

    defer linhas.Closer()

    produts != []Produto{}

    for lihas.Next() {
        var produto Produto
        
        err := linhas.Scan(
            &produto.id,
            &produto.Descricao,
            &produto.Preco,
            &produto.Quantidade,
            &produto.Cartegoria_id,
            &produto.Cartegoria.Nome,
        )

        if err != nil {
            return nil, err
        }

        produtos = append(produtos, produto)
    }

    return produtos, nil
}
