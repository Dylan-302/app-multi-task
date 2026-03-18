#!/bin/bash
set -e

echo "⏳ Waiting for server to start..."
sleep 2

echo "✅ 1. Creating Savings Account for Alice..."
RES1=$(curl -s -X POST http://localhost:8080/accounts \
     -H "Content-Type: application/json" \
     -d '{"owner": "Alice", "type": "savings"}')
echo $RES1
ID1=$(echo $RES1 | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo "Alice ID: $ID1"

echo "✅ 2. Creating Checking Account for Bob..."
RES2=$(curl -s -X POST http://localhost:8080/accounts \
     -H "Content-Type: application/json" \
     -d '{"owner": "Bob", "type": "checking"}')
echo $RES2
ID2=$(echo $RES2 | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo "Bob ID: $ID2"

echo "✅ 3. Listing Accounts..."
curl -s -X GET http://localhost:8080/accounts | grep Alice

echo "✅ 4. Depositing 1000 into Alice's Account..."
curl -s -X POST http://localhost:8080/accounts/$ID1/deposit \
     -H "Content-Type: application/json" \
     -d '{"amount": 1000.0}'

echo "✅ 5. Withdrawing 200 from Alice's Account..."
curl -s -X POST http://localhost:8080/accounts/$ID1/withdraw \
     -H "Content-Type: application/json" \
     -d '{"amount": 200.0}'

echo "✅ 6. Transferring 300 from Alice to Bob..."
curl -s -X POST http://localhost:8080/transfers \
     -H "Content-Type: application/json" \
     -d '{
       "from_account_id": "'"$ID1"'",
       "to_account_id": "'"$ID2"'",
       "amount": 300.0
     }'

echo "✅ 7. Checking Alice's Balance (Expected: 500)..."
curl -s -X GET http://localhost:8080/accounts/$ID1

echo "✅ 8. Checking Bob's Balance (Expected: 300)..."
curl -s -X GET http://localhost:8080/accounts/$ID2

echo "✅ 9. Checking Alice's Transaction History..."
curl -s -X GET http://localhost:8080/accounts/$ID1/transactions
