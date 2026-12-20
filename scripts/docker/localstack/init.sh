#!/bin/bash
# Provisiona os recursos AWS usados pelo ledger-config no LocalStack local.
# Idempotente: pode rodar novamente quando o container for reiniciado.
set -euo pipefail

TABLE_NAME="ConfigTable"

awslocal dynamodb create-table \
  --table-name "$TABLE_NAME" \
  --attribute-definitions \
    AttributeName=org_id,AttributeType=S \
    AttributeName=config_id,AttributeType=S \
    AttributeName=filters,AttributeType=S \
  --key-schema \
    AttributeName=org_id,KeyType=HASH \
    AttributeName=config_id,KeyType=RANGE \
  --billing-mode PROVISIONED \
  --provisioned-throughput ReadCapacityUnits=20,WriteCapacityUnits=20 \
  --global-secondary-indexes '[
    {
      "IndexName": "GSI-Index",
      "KeySchema": [
        {"AttributeName": "org_id", "KeyType": "HASH"},
        {"AttributeName": "filters", "KeyType": "RANGE"}
      ],
      "Projection": {"ProjectionType": "ALL"},
      "ProvisionedThroughput": {"ReadCapacityUnits": 1, "WriteCapacityUnits": 1}
    }
  ]' >/dev/null 2>&1 || true

put_config_item() {
  local item="$1" config_id="$2"
  awslocal dynamodb put-item --table-name "$TABLE_NAME" --item "$item" >/dev/null
  echo "localstack-init: ConfigTable $config_id ok"
}

# Configuração platform inicial, equivalente à criada pelo Terraform.
ITEM="$(cat <<'JSON'
{
  "config_id": {"S": "ledger-101"},
  "filters": {"S": "TENANT#LEDGER#PROGRAMID#0000#EVENTTYPEID#101"},
  "org_id": {"S": "LEDGER"},
  "description": {"S": "Compra a vista"},
  "level": {"S": "platform"},
  "enable": {"BOOL": true},
  "version": {"N": "3"},
  "processing_code": {"S": "101"},
  "created_at": {"S": "2026-01-01T00:00:00Z"},
  "updated_at": {"S": "2026-01-01T00:00:00Z"},
  "scripts": {"L": [
    {"M": {
      "expression": {"S": "Amounts.TRANSACTION_AMOUNT + Fees.IOF"},
      "script_id": {"N": "101"},
      "description": {"S": "Compra a vista - Cartão"},
      "flow": {"S": "regular"}
    }},
    {"M": {
      "expression": {"S": "Amounts.TRANSACTION_AMOUNT - Fees.IOF"},
      "script_id": {"N": "101"},
      "description": {"S": "Compra a vista - PIX"},
      "flow": {"S": "migration"}
    }},
    {"M": {
      "expression": {"S": "Sum(Amounts)"},
      "script_id": {"N": "101"},
      "description": {"S": "Compra a vista - Saldo"},
      "flow": {"S": "balances"}
    }}
  ]}
}
JSON
)"
put_config_item "$ITEM" "ledger-101"

# Configs de teste para as chaves de saldo emitidas pela balances-api.
seed_balance_config_item() {
  local code="$1" balance="$2" description="$3" item
  item="$(cat <<JSON
{
  "config_id": {"S": "ledger-$code"},
  "filters": {"S": "TENANT#LEDGER#PROGRAMID#0000#EVENTTYPEID#$code"},
  "org_id": {"S": "LEDGER"},
  "description": {"S": "$description"},
  "level": {"S": "platform"},
  "enable": {"BOOL": true},
  "version": {"N": "3"},
  "processing_code": {"S": "$code"},
  "created_at": {"S": "2026-01-01T00:00:00Z"},
  "updated_at": {"S": "2026-01-01T00:00:00Z"},
  "scripts": {"L": [
    {"M": {
      "expression": {"S": "Amounts.$balance"},
      "script_id": {"N": "$code"},
      "description": {"S": "$description - regular"},
      "flow": {"S": "regular"}
    }},
    {"M": {
      "expression": {"S": "Amounts.$balance"},
      "script_id": {"N": "$code"},
      "description": {"S": "$description - migration"},
      "flow": {"S": "migration"}
    }},
    {"M": {
      "expression": {"S": "Amounts.$balance"},
      "script_id": {"N": "$code"},
      "description": {"S": "$description - balances"},
      "flow": {"S": "balances"}
    }}
  ]}
}
JSON
)"
  put_config_item "$item" "ledger-$code"
}

seed_balance_config_item "201" "available" "Saldo disponível"
seed_balance_config_item "202" "savings" "Saldo poupança"
seed_balance_config_item "203" "blocked" "Saldo bloqueado"

TOPIC_ARN="$(awslocal sns create-topic --name config-sns-topic --query TopicArn --output text)"
QUEUE_URL="$(awslocal sqs create-queue --queue-name script-sqs-queue --query QueueUrl --output text)"
QUEUE_ARN="$(awslocal sqs get-queue-attributes \
  --queue-url "$QUEUE_URL" \
  --attribute-names QueueArn \
  --query 'Attributes.QueueArn' \
  --output text)"

# Evita duplicar a inscrição quando o script roda novamente.
EXISTING="$(awslocal sns list-subscriptions-by-topic \
  --topic-arn "$TOPIC_ARN" \
  --query "Subscriptions[?Endpoint=='$QUEUE_ARN'].SubscriptionArn" \
  --output text)"
if [ -z "$EXISTING" ]; then
  awslocal sns subscribe \
    --topic-arn "$TOPIC_ARN" \
    --protocol sqs \
    --notification-endpoint "$QUEUE_ARN" >/dev/null
fi

echo "localstack-init: ledger-config pronto"
