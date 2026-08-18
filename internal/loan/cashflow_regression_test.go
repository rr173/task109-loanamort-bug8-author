package loan_test

import (
	"context"
	"testing"

	"task109-loanamort/internal/loan"
	"task109-loanamort/internal/store"
)

func TestCashflowKeepsPrepaymentBucketAndRemainingBalance(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(t.TempDir() + "/loan.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := loan.New(db)
	b, err := svc.CreateBorrower(ctx, loan.CreateBorrowerRequest{Name: "borrower"})
	if err != nil {
		t.Fatal(err)
	}
	l, err := svc.CreateLoan(ctx, loan.CreateLoanRequest{BorrowerID: b.BorrowerID, PrincipalCents: 100000, AnnualPercent: 12, Periods: 4, Type: loan.EqualInstallment})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = svc.Prepay(ctx, l.LoanID, loan.PrepayRequest{AmountCents: 10000, Strategy: loan.ReducePayment}); err != nil {
		t.Fatal(err)
	}
	cf, err := svc.Cashflow(ctx, l.LoanID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cf.Ledger[loan.PaymentPrepayment]; !ok {
		t.Fatalf("ledger missing prepayment bucket: %#v", cf.Ledger)
	}
	bal, err := svc.Balance(ctx, l.LoanID, -1)
	if err != nil {
		t.Fatal(err)
	}
	if cf.Remaining != bal.Outstanding {
		t.Fatalf("remaining=%d, balance=%d", cf.Remaining, bal.Outstanding)
	}
}
