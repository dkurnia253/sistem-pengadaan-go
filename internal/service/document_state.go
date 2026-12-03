package service

import (
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

type DocumentStatus string

const (
	SalesOrderStatus       DocumentStatus = "SO"
	SalesDeliveryStatus    DocumentStatus = "SO delivery"
	PurchaseApprovalStatus DocumentStatus = "PO approval"
	PurchaseReceiptStatus  DocumentStatus = "PO receipt"
	ReceiveNoteStatus      DocumentStatus = "RN"
	DeliveryNoteStatus     DocumentStatus = "DN"
	InvoicePaymentStatus   DocumentStatus = "Invoice"
)

type statusPair struct {
	from string
	to   string
}

var documentStates = map[DocumentStatus]map[string]struct{}{
	SalesOrderStatus: {
		"Active": {}, "Cancelled": {},
	},
	SalesDeliveryStatus: {
		"Open": {}, "Partial Delivered": {}, "Delivered": {},
	},
	PurchaseApprovalStatus: {
		"Pending": {}, "Approved": {}, "Rejected": {}, "Cancelled": {},
	},
	PurchaseReceiptStatus: {
		"Open": {}, "Partial": {}, "Completed": {},
	},
	ReceiveNoteStatus: {
		"Posted": {}, "Cancelled": {},
	},
	DeliveryNoteStatus: {
		"On Delivery": {}, "Delivered": {}, "Cancelled": {},
	},
	InvoicePaymentStatus: {
		"Menunggu SP2D": {}, "Cair Lunas": {},
	},
}

var allowedStatusTransitions = map[DocumentStatus]map[statusPair]struct{}{
	SalesOrderStatus: {
		{from: "Active", to: "Cancelled"}: {},
	},
	SalesDeliveryStatus: {
		{from: "Open", to: "Partial Delivered"}:      {},
		{from: "Open", to: "Delivered"}:              {},
		{from: "Partial Delivered", to: "Open"}:      {},
		{from: "Partial Delivered", to: "Delivered"}: {},
		{from: "Delivered", to: "Open"}:              {},
		{from: "Delivered", to: "Partial Delivered"}: {},
	},
	PurchaseApprovalStatus: {
		{from: "Pending", to: "Approved"}:  {},
		{from: "Pending", to: "Rejected"}:  {},
		{from: "Rejected", to: "Approved"}: {},
		{from: "Approved", to: "Rejected"}: {},
	},
	PurchaseReceiptStatus: {
		{from: "Open", to: "Partial"}:      {},
		{from: "Open", to: "Completed"}:    {},
		{from: "Partial", to: "Open"}:      {},
		{from: "Partial", to: "Completed"}: {},
		{from: "Completed", to: "Open"}:    {},
		{from: "Completed", to: "Partial"}: {},
	},
	ReceiveNoteStatus: {
		{from: "Posted", to: "Cancelled"}: {},
	},
	DeliveryNoteStatus: {
		{from: "On Delivery", to: "Delivered"}: {},
		{from: "Delivered", to: "Cancelled"}:   {},
	},
	InvoicePaymentStatus: {
		{from: "Menunggu SP2D", to: "Cair Lunas"}: {},
		{from: "Cair Lunas", to: "Menunggu SP2D"}: {},
	},
}

func CanTransition(document DocumentStatus, from, to string) bool {
	if from == to {
		_, known := documentStates[document][from]
		return known
	}
	_, allowed := allowedStatusTransitions[document][statusPair{from: from, to: to}]
	return allowed
}

func Transition(document DocumentStatus, from, to string) error {
	if CanTransition(document, from, to) {
		return nil
	}
	return &domain.StatusTransitionError{
		Document: string(document),
		From:     from,
		To:       to,
	}
}

func transitionValidator(document DocumentStatus) repository.StatusTransitionValidator {
	return func(from, to string) error {
		return Transition(document, from, to)
	}
}
