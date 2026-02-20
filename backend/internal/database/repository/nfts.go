package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/database/utils"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"gorm.io/gorm"
)

type MyNFTItem struct {
	ChainID  uint64 `json:"chain_id"`
	Contract string `json:"contract"`
	TokenID  string `json:"token_id"`
	Owner    string `json:"owner"`
}

type GetMyNFTParams struct {
	UserID   uint
	ChainID  uint64
	Contract string
	TokenID  string
}

type ListMyNFTsParams struct {
	UserID  uint
	ChainID uint64
	Limit   int
}

func (r *Repository) ListMyNFTs(ctx context.Context, p ListMyNFTsParams) ([]MyNFTItem, error) {
	if p.Limit <= 0 {
		p.Limit = 50
	}
	if p.Limit > 200 {
		p.Limit = 200
	}

	wallets, err := r.ListVerifiedUserWallets(ctx, p.UserID, uint(p.ChainID))
	if err != nil {
		return nil, err
	}
	if len(wallets) == 0 {
		return []MyNFTItem{}, nil
	}

	addrs := make([]string, 0, len(wallets))
	for _, w := range wallets {
		addrs = append(addrs, strings.ToLower(w.Address))
	}

	q := r.DB.WithContext(ctx).
		Model(&models.NFTOwnership{}).
		Where("chain_id = ? AND LOWER(owner) IN ?", p.ChainID, addrs)

	var owns []models.NFTOwnership
	if err := q.
		Order("token_id::numeric ASC").
		Limit(p.Limit).
		Find(&owns).Error; err != nil {
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to list NFT ownerships", err)
	}
	if len(owns) == 0 {
		return []MyNFTItem{}, nil
	}

	out := make([]MyNFTItem, 0, len(owns))
	for _, o := range owns {
		item := MyNFTItem{
			ChainID:  o.ChainID,
			Contract: o.Contract,
			TokenID:  o.TokenID,
			Owner:    o.Owner,
		}

		out = append(out, item)
	}
	return out, nil
}

func (r *Repository) GetMyNFT(ctx context.Context, p GetMyNFTParams) (*MyNFTItem, error) {
	wallets, err := r.ListVerifiedUserWallets(ctx, p.UserID, uint(p.ChainID))
	if err != nil {
		return nil, err
	}
	if len(wallets) == 0 {
		return nil, xerrors.Wrap(xerrors.NotFound, "no verified wallets found for user", nil)
	}
	addrs := make([]string, 0, len(wallets))
	for _, w := range wallets {
		addrs = append(addrs, w.Address)
	}

	var own models.NFTOwnership
	err = r.DB.WithContext(ctx).
		Model(&models.NFTOwnership{}).
		Where("chain_id = ? AND contract = ? AND token_id = ?", p.ChainID, p.Contract, p.TokenID).
		First(&own).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, xerrors.Wrap(xerrors.NotFound, "NFT not found", nil)
		}
		return nil, xerrors.Wrap(xerrors.ServerErr, "failed to query NFT ownership", err)
	}

	ownedByUser := false
	for _, a := range addrs {
		if utils.EqualAddr(a, own.Owner) {
			ownedByUser = true
			break
		}
	}
	if !ownedByUser {
		return nil, xerrors.Wrap(xerrors.Forbidden, "NFT not owned by user", nil)
	}

	return &MyNFTItem{
		ChainID:  own.ChainID,
		Contract: own.Contract,
		TokenID:  own.TokenID,
		Owner:    own.Owner,
	}, nil
}
