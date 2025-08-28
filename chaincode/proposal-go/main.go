package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ====== DATA MODEL ======
type Proposal struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Details string `json:"details"`
	Status  string `json:"status"`  // e.g., "SUBMITTED", "APPROVED", "REJECTED"
	Owner   string `json:"owner"`   // MSP ID of submitter (Org1MSP expected)
}

// ====== SMART CONTRACT ======
type ProposalContract struct {
	contractapi.Contract
}

// helper: get client MSP ID
func (pc *ProposalContract) clientMSPID(ctx contractapi.TransactionContextInterface) (string, error) {
	cid := ctx.GetClientIdentity()
	mspID, err := cid.GetMSPID()
	if err != nil {
		return "", fmt.Errorf("failed to get MSP ID: %v", err)
	}
	return mspID, nil
}

// SubmitProposal: Startup submits a proposal
func (pc *ProposalContract) SubmitProposal(ctx contractapi.TransactionContextInterface, id, title, details string) error {
	exists, err := pc.ProposalExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("proposal %s already exists", id)
	}

	mspID, err := pc.clientMSPID(ctx)
	if err != nil {
		return err
	}

	prop := Proposal{
		ID:      id,
		Title:   title,
		Details: details,
		Status:  "SUBMITTED",
		Owner:   mspID,
	}
	bytes, _ := json.Marshal(prop)
	return ctx.GetStub().PutState(id, bytes)
}

// ReadProposal: anyone on the channel can read
func (pc *ProposalContract) ReadProposal(ctx contractapi.TransactionContextInterface, id string) (*Proposal, error) {
	bytes, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("read error: %v", err)
	}
	if bytes == nil {
		return nil, fmt.Errorf("proposal %s not found", id)
	}
	var p Proposal
	if err := json.Unmarshal(bytes, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdateStatus: only Validator (Org2MSP) can update
func (pc *ProposalContract) UpdateStatus(ctx contractapi.TransactionContextInterface, id, newStatus string) error {
	mspID, err := pc.clientMSPID(ctx)
	if err != nil {
		return err
	}
	if mspID != "Org2MSP" {
		return fmt.Errorf("permission denied: only Org2MSP (Validator) can update status, got %s", mspID)
	}

	prop, err := pc.ReadProposal(ctx, id)
	if err != nil {
		return err
	}
	prop.Status = newStatus
	bytes, _ := json.Marshal(prop)
	return ctx.GetStub().PutState(id, bytes)
}

// GetAllProposals: list everything
func (pc *ProposalContract) GetAllProposals(ctx contractapi.TransactionContextInterface) ([]*Proposal, error) {
	iter, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer iter.Close()

	var out []*Proposal
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var p Proposal
		if err := json.Unmarshal(resp.Value, &p); err == nil {
			out = append(out, &p)
		}
	}
	return out, nil
}

// ProposalExists: helper
func (pc *ProposalContract) ProposalExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	bytes, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, err
	}
	return bytes != nil, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(ProposalContract))
	if err != nil {
		panic(err)
	}
	if err := chaincode.Start(); err != nil {
		panic(err)
	}
}
