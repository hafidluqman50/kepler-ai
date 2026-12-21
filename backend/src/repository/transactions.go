package repository

import (
    "context"

    "gorm.io/gorm"
)

type Transactions struct {
    DB *gorm.DB
}

// ctx: request context.
// work: the workflow steps, given repositories bound to the transaction.
func (transactions *Transactions) Run(ctx context.Context, work func(repositories *Registry) error) error {
    return transactions.DB.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
        return work(NewRegistry(transaction))
    })
}
