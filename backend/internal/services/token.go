package services

import (
	"context"
	"strconv"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/evm"
	"github.com/ChoKssa/war-asset/internal/ipfs"
	"github.com/ethereum/go-ethereum/common"
)

type TokenizationService struct {
	Repo   *repository.Repository
	Pinata *ipfs.Pinata
	EVM    *evm.Client
}

func buildMetadata(req *models.TokenizationRequest, pinata *ipfs.Pinata) map[string]interface{} {
	images := make([]map[string]string, len(req.TokenizationImages))
	for i, img := range req.TokenizationImages {
		images[i] = map[string]string{
			"ipfs_cid":    img.Cid,
			"gateway_url": pinata.CIDToHTTPURL(img.Cid),
		}
	}

	return map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"images":      images,
	}
}

func (s *TokenizationService) ProcessAccepted(ctx context.Context, requestID uint) error {
	req, err := s.Repo.GetTokenizationRequestByID(ctx, requestID)
	if err != nil {
		return err
	}

	metadata := buildMetadata(req, s.Pinata)

	cid, err := s.Pinata.UploadJSON(ctx, "tokenization-"+strconv.Itoa(int(req.ID))+".json", metadata)
	if err != nil {
		_ = s.Repo.MarkTokenizationFailed(ctx, requestID, "pinata_upload_failed: "+err.Error())
		return err
	}
	tokenURI := s.Pinata.CIDToTokenURI(cid)

	if err := s.Repo.SetTokenizationMetadata(ctx, requestID, cid, tokenURI); err != nil {
		_ = s.Repo.MarkTokenizationFailed(ctx, requestID, "db_set_metadata_failed: "+err.Error())
		return err
	}

	txHash, err := s.EVM.MintMiniatureNFT(ctx, common.HexToAddress(req.UserWallet.Address), tokenURI)
	if err != nil {
		_ = s.Repo.MarkTokenizationFailed(ctx, requestID, "mint_submit_failed: "+err.Error())
		return err
	}

	if err := s.Repo.MarkTokenizationMintSubmitted(ctx, requestID, txHash); err != nil {
		_ = s.Repo.MarkTokenizationFailed(ctx, requestID, "db_mark_mint_submitted_failed: "+err.Error())
		return err
	}

	return nil
}
