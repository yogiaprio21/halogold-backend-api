package usecase

import (
	"errors"
	"fmt"

	"halogold-backend-api/constants"
	"halogold-backend-api/dto"
	"halogold-backend-api/entity"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInsufficientBalance = errors.New("insufficient gold balance")
)

type TransactionRepository interface {
	Create(tx *entity.Transaction) error
	FindAll() ([]entity.Transaction, error)
	FindByUserID(userID uint) ([]entity.Transaction, error)
}

type UserRepository interface {
	FindByID(id uint) (*entity.User, error)
}

type TransactionUsecase struct {
	txRepo   TransactionRepository
	userRepo UserRepository
}

func NewTransactionUsecase(txRepo TransactionRepository, userRepo UserRepository) *TransactionUsecase {
	return &TransactionUsecase{
		txRepo:   txRepo,
		userRepo: userRepo,
	}
}

func (u *TransactionUsecase) Buy(req dto.BuyRequest) (*dto.BuyResponse, error) {
	user, err := u.userRepo.FindByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w", ErrUserNotFound)
	}
	if user == nil {
		return nil, fmt.Errorf("%w", ErrUserNotFound)
	}

	price := constants.GoldPricePerGram
	gram := req.Amount / float64(price)

	tx := &entity.Transaction{
		UserID: req.UserID,
		Type:   "buy",
		Amount: req.Amount,
		Gram:   gram,
	}

	if err := u.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return &dto.BuyResponse{
		Gram:  gram,
		Price: float64(price),
	}, nil
}

func (u *TransactionUsecase) Sell(req dto.SellRequest) (*dto.SellResponse, error) {
	user, err := u.userRepo.FindByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w", ErrUserNotFound)
	}
	if user == nil {
		return nil, fmt.Errorf("%w", ErrUserNotFound)
	}

	transactions, err := u.txRepo.FindByUserID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user transactions: %w", err)
	}

	var totalGram float64
	for _, t := range transactions {
		if t.Type == "buy" {
			totalGram += t.Gram
		} else if t.Type == "sell" {
			totalGram -= t.Gram
		}
	}

	if totalGram < req.Gram {
		return nil, fmt.Errorf("%w", ErrInsufficientBalance)
	}

	price := constants.GoldPricePerGram
	amount := req.Gram * float64(price)

	tx := &entity.Transaction{
		UserID: req.UserID,
		Type:   "sell",
		Amount: amount,
		Gram:   req.Gram,
	}

	if err := u.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return &dto.SellResponse{
		Amount: amount,
	}, nil
}

func (u *TransactionUsecase) GetTransactions() (*dto.TransactionsResponse, error) {
	transactions, err := u.txRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	var response []dto.TransactionResponse
	for _, t := range transactions {
		response = append(response, dto.TransactionResponse{
			ID:        t.ID,
			UserID:    t.UserID,
			Type:      t.Type,
			Amount:    t.Amount,
			Gram:      t.Gram,
			CreatedAt: t.CreatedAt,
		})
	}

	if response == nil {
		response = []dto.TransactionResponse{}
	}

	return &dto.TransactionsResponse{
		Transactions: response,
	}, nil
}
