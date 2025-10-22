package main

import (
	pb2 "awesomeProject/pb"
	"context"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

// KaspaAdress - wallet adress
const KaspaAdress = "kaspatest:qzhs3ln3g8q70w46prnga9qpmt7e9j9dswvntrwgac8v4q8wgyv8gmcgpsz7g"

// KaspaAdressPassword - wallet password
const KaspaAdressPassword = "123"

func createTestClient(t *testing.T) (pb2.KaspawalletdClient, func()) {
	conn, err := grpc.Dial("127.0.0.1:8082", grpc.WithInsecure())
	if err != nil {
		t.Fatalf("Failed to dial server: %v", err)
	}

	client := pb2.NewKaspawalletdClient(conn)

	cleanup := func() {
		if err := conn.Close(); err != nil {
			t.Logf("Failed to close connection: %v", err)
		}
	}

	return client, cleanup
}

func Test_GetBalance(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.GetBalance(context.Background(), &pb2.GetBalanceRequest{})

	if err != nil {
		t.Fatalf("GetBalance failed: %v", err)
	}
	log.Printf("GetBalance: %v", resp)
}

func Test_GetExternalSpendableUTXOs(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.GetExternalSpendableUTXOs(context.Background(), &pb2.GetExternalSpendableUTXOsRequest{
		Address: KaspaAdress,
	})

	if err != nil {
		t.Fatalf("GetExternalSpendableUTXOs failed: %v", err)
	}
	log.Printf("GetExternalSpendableUTXOs: %v", resp)
	assert.NotEmpty(t, resp.Entries)
}

func Test_CreateUnsignedTx(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.CreateUnsignedTransactions(context.Background(), &pb2.CreateUnsignedTransactionsRequest{
		Address:   KaspaAdress,
		Amount:    1000000000000,
		FeePolicy: &pb2.FeePolicy{FeePolicy: &pb2.FeePolicy_MaxFee{MaxFee: 4000}},
	})

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Response: %v", resp)
	assert.NotEmpty(t, resp.UnsignedTransactions[0])
}

func Test_ShowAddresses(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.ShowAddresses(context.Background(), &pb2.ShowAddressesRequest{})
	if err != nil {
		t.Fatalf("ShowAddresses failed: %v", err)
	}
	log.Printf("ShowAddresses: %v", resp)
	assert.NotEmpty(t, resp.Address)
}

func Test_NewAddress(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.NewAddress(context.Background(), &pb2.NewAddressRequest{})
	if err != nil {
		t.Fatalf("NewAddress failed: %v", err)
	}
	log.Printf("NewAddress: %v", resp)
	assert.NotEmpty(t, resp.Address)
}

func Test_Broadcast(t *testing.T) {
	t.Skip("Skip Test_Broadcast")

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.Broadcast(context.Background(), &pb2.BroadcastRequest{
		Transactions: [][]byte{[]byte("\x12l\n$\n\"\n \x08?\xce\xf8\x18\x97\x96\xbb\xf4\x9a!\xfd5Nf\x0f\xc1PO\xb74p\xafn\xd8\x14\x96'+\xc6&\t\x12BAZ\xde˙\xa6\x14\xb4\xea\x03\xfc\xe8\xaaHގ\xa8\x05\x94|\x0b\\\xb9}\x17\xd1\xee\x1c\xb2M\xcf.\xc4ZlV\x91?;\x1f\x91\xa6Pه\xbe\x16\x84j\x9eŮC\n\xfb\x8a\xf9\x99\x0cd\x04\\\x80d1\x01 \x01\x12l\n$\n\"\n \xdf\x0c\x84\xea\xfd\xa4x\xa7\x1b\xd01\xeb\xe2\x00\x0c\xad\x1dPS\xd4)\xea̼:\x9c\xee\xdc+eK\xdc\x12BA\xcb(\x07\xbaN\xfeG\xad\xfd\xae\xa2\x06<\xfa\xd6P\xf8\x9f/\xa3 C,\xf3;\xb6ϱio\xc15O9\x07g$},oI\xac\xddm4\xb6\xf7\x9e\xff\x85\xbfwS\x81x\xc1\xd90Wz\"\x1cW~\x01 \x01\x1a-\x08\x80\xa0\x94\xa5\x8d\x1d\x12$\n\" \xaf\x08\xfeqA\xc1纺\x08掔\x01\xda\xfd\x92ȭ\x83\x995\x8d\xc8\xee\x0eʀ\xeeA\x18t\xac\x1a-\x08\xae\xb7\xdb\xc3\xf4\x02\x12$\n\" Wlђ\xa4\x89\x1a\xe2\xbf:M\xddJeے.\xeb\xcax\xcf\xd1\xf8\x0c\xaf\xa3cY\x93\x0c\xc3\xf6\xac*\x16\n\x14\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")},
		IsDomain:     true,
	})

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Broadcast: %v", resp)
}

func Test_BroadcastReplacement(t *testing.T) {
	t.Skip("Skip Test_BroadcastReplacement")

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.BroadcastReplacement(context.Background(), &pb2.BroadcastRequest{
		Transactions: [][]byte{[]byte("\x12l\n$\n\"\n \x08?\xce\xf8\x18\x97\x96\xbb\xf4\x9a!\xfd5Nf\x0f\xc1PO\xb74p\xafn\xd8\x14\x96'+\xc6&\t\x12BAZ\xde˙\xa6\x14\xb4\xea\x03\xfc\xe8\xaaHގ\xa8\x05\x94|\x0b\\\xb9}\x17\xd1\xee\x1c\xb2M\xcf.\xc4ZlV\x91?;\x1f\x91\xa6Pه\xbe\x16\x84j\x9eŮC\n\xfb\x8a\xf9\x99\x0cd\x04\\\x80d1\x01 \x01\x12l\n$\n\"\n \xdf\x0c\x84\xea\xfd\xa4x\xa7\x1b\xd01\xeb\xe2\x00\x0c\xad\x1dPS\xd4)\xea̼:\x9c\xee\xdc+eK\xdc\x12BA\xcb(\x07\xbaN\xfeG\xad\xfd\xae\xa2\x06<\xfa\xd6P\xf8\x9f/\xa3 C,\xf3;\xb6ϱio\xc15O9\x07g$},oI\xac\xddm4\xb6\xf7\x9e\xff\x85\xbfwS\x81x\xc1\xd90Wz\"\x1cW~\x01 \x01\x1a-\x08\x80\xa0\x94\xa5\x8d\x1d\x12$\n\" \xaf\x08\xfeqA\xc1纺\x08掔\x01\xda\xfd\x92ȭ\x83\x995\x8d\xc8\xee\x0eʀ\xeeA\x18t\xac\x1a-\x08\xae\xb7\xdb\xc3\xf4\x02\x12$\n\" Wlђ\xa4\x89\x1a\xe2\xbf:M\xddJeے.\xeb\xcax\xcf\xd1\xf8\x0c\xaf\xa3cY\x93\x0c\xc3\xf6\xac*\x16\n\x14\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")},
		IsDomain:     true,
	})

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Broadcast: %v", resp)
}

func Test_Send(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.Send(context.Background(), &pb2.SendRequest{
		ToAddress: KaspaAdress,
		Password:  KaspaAdressPassword,
		Amount:    1000000000000,
		FeePolicy: &pb2.FeePolicy{FeePolicy: &pb2.FeePolicy_MaxFee{MaxFee: 4000}},
	})

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Send: %v", resp)
	assert.NotEmpty(t, resp.TxIds)
}

func Test_Sign(t *testing.T) {
	t.Skip("Skip Test_Sign")

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.Sign(context.Background(), &pb2.SignRequest{
		UnsignedTransactions: [][]byte{[]byte("\n\xca\x01\x12(\n$\n\"\n \x08?\xce\xf8\x18\x97\x96\xbb\xf4\x9a!\xfd5Nf\x0f\xc1PO\xb74p\xafn\xd8\x14\x96'+\xc6&\t \x01\x12(\n$\n\"\n \xdf\x0c\x84\xea\xfd\xa4x\xa7\x1b\xd01\xeb\xe2\x00\x0c\xad\x1dPS\xd4)\xea̼:\x9c\xee\xdc+eK\xdc \x01\x1a-\x08\x80\xa0\x94\xa5\x8d\x1d\x12$\n\" \xaf\x08\xfeqA\xc1纺\x08掔\x01\xda\xfd\x92ȭ\x83\x995\x8d\xc8\xee\x0eʀ\xeeA\x18t\xac\x1a-\x08\xae\xb7\xdb\xc3\xf4\x02\x12$\n\" Wlђ\xa4\x89\x1a\xe2\xbf:M\xddJeے.\xeb\xcax\xcf\xd1\xf8\x0c\xaf\xa3cY\x93\x0c\xc3\xf6\xac*\x16\n\x14\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")},
		Password:             KaspaAdressPassword,
	})

	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Sign: %v", resp)
	assert.NotEmpty(t, resp.SignedTransactions)
}

func Test_GetVersion(t *testing.T) {

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.GetVersion(context.Background(), &pb2.GetVersionRequest{})
	if err != nil {
		t.Fatalf("GetVersion failed: %v", err)
	}
	log.Printf("GetVersion: %v", resp)
	assert.Equal(t, resp.Version, "1.0.1")
}

func Test_BumpFee(t *testing.T) {
	t.Skip("Skip Test_BumpFee")

	client, cleanup := createTestClient(t)
	defer cleanup()

	resp, err := client.BumpFee(context.Background(), &pb2.BumpFeeRequest{
		Password: KaspaAdressPassword,
		From:     []string{KaspaAdress},
		TxId:     "\n\xca\x01\x12(\n$\n\"\n \xb3?\xa6-\x1f\x12\x05ǲ+\xbe\xde\xd2+ұ\xaec7\xa1&)\x0f\xb0y=\xc7\xd5\x01\x19\xcf\xfa \x01\x12(\n$\n\"\n ?\xb7t\x8b\xce-\xcf\xe2\xf8\xcd$\xee+\x7f\xb5\x89\xc0-8\xb1\x82\x9e\xb6\x8e\xeb\xdf\xd1x6\xf2\x13t \x01\x1a-\x08\x80\xa0\x94\xa5\x8d\x1d\x12$\n\" \xaf\x08\xfeqA\xc1纺\x08掔\x01\xda\xfd\x92ȭ\x83\x995\x8d\xc8\xee\x0eʀ\xeeA\x18t\xac\x1a-\x08\xae\xb7\xdb\xc3\xf4\x02\x12$\n\" <2\xd5\xe5$\x1c\x05\x08Ҫ\xc9<,F\x0c\x98y\x88\x85\xad:\xd5+E\x1c\x90\xca3\xb1#\x08J\xac*\x16\n\x14\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00",
	})
	if err != nil {
		t.Fatalf("BumpFee failed: %v", err)
	}
	log.Printf("BumpFee: %v", resp)
	assert.NotEmpty(t, resp.TxIds)
	assert.NotEmpty(t, resp.Transactions)
}

func Test_Shutdown(t *testing.T) {
	t.Skip("Skipping Test_Shutdown")

	client, cleanup := createTestClient(t)
	defer cleanup()

	_, err := client.Shutdown(context.Background(), &pb2.ShutdownRequest{})
	assert.NoError(t, err)
}

func Test_CreateUnsignedTx_Sign_Broadcast(t *testing.T) {
	client, cleanup := createTestClient(t)
	defer cleanup()

	respCreate, errCreate := client.CreateUnsignedTransactions(context.Background(), &pb2.CreateUnsignedTransactionsRequest{
		Address:   KaspaAdress,
		Amount:    1000,
		FeePolicy: &pb2.FeePolicy{FeePolicy: &pb2.FeePolicy_MaxFee{MaxFee: 4000}},
	})

	if errCreate != nil {
		log.Fatal(errCreate)
	}
	log.Printf("Response: %v", respCreate)
	assert.NotEmpty(t, respCreate.UnsignedTransactions[0])

	respSign, errSign := client.Sign(context.Background(), &pb2.SignRequest{
		UnsignedTransactions: respCreate.UnsignedTransactions,
		Password:             KaspaAdressPassword,
	})

	if errSign != nil {
		log.Fatal(errSign)
	}
	log.Printf("Sign: %v", respSign)
	assert.NotEmpty(t, respSign.SignedTransactions)

	respBroadcast, errBroadcast := client.Broadcast(context.Background(), &pb2.BroadcastRequest{
		Transactions: respSign.SignedTransactions,
		IsDomain:     true,
	})
	if errBroadcast != nil {
		log.Fatal(errBroadcast)
	}
	log.Printf("Broadcast: %v", respBroadcast)
	assert.NotEmpty(t, respBroadcast.TxIds)
}
