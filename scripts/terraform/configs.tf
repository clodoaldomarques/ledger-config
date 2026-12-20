resource "aws_dynamodb_table_item" "ledger-101" {
  table_name = aws_dynamodb_table.ConfigTable.name
  hash_key   = aws_dynamodb_table.ConfigTable.hash_key
  range_key  = aws_dynamodb_table.ConfigTable.range_key

  item = jsonencode({
    "config_id"       = { "S" = "ledger-101" },
    "filters"         = { "S" = "TENANT#LEDGER#PROGRAMID#0000#EVENTTYPEID#101" },
    "org_id"          = { "S" = "LEDGER" },
    "description"     = { "S" = "Compra a vista" },
    "level"           = { "S" = "platform" },
    "enable"          = { "BOOL" = true },
    "version"         = { "N" = "3" },
    "processing_code" = { "S" = "101" },
    "created_at"      = { "S" = timestamp() },
    "updated_at"      = { "S" = timestamp() },
    "scripts" = { "L" : [
      {
        "M" : {
          "expression" : { "S" : "Amounts.TRANSACTION_AMOUNT + Fees.IOF" },
          "script_id" : { "N" : "101" },
          "description" : { "S" : "Compra a vista - Cartão" },
          "flow" : { "S" : "regular" },
        }
      },
      {
        "M" : {
          "expression" : { "S" : "Amounts.TRANSACTION_AMOUNT - Fees.IOF" },
          "script_id" : { "N" : "101" },
          "description" : { "S" : "Compra a vista - PIX" },
          "flow" : { "S" : "migration" },
        }
      },
      {
        "M" : {
          "expression" : { "S" : "Sum(Amounts)" },
          "script_id" : { "N" : "101" },
          "description" : { "S" : "Compra a vista - Saldo" },
          "flow" : { "S" : "balances" },
        }
      }
    ] }
  })
}

locals {
  ledger_balance_configs = {
    "201" = { balance = "available", description = "Saldo disponível" }
    "202" = { balance = "savings", description = "Saldo poupança" }
    "203" = { balance = "blocked", description = "Saldo bloqueado" }
  }
}

# Configs de teste para as chaves de saldo emitidas pela balances-api.
resource "aws_dynamodb_table_item" "ledger-balance" {
  for_each = local.ledger_balance_configs

  table_name = aws_dynamodb_table.ConfigTable.name
  hash_key   = aws_dynamodb_table.ConfigTable.hash_key
  range_key  = aws_dynamodb_table.ConfigTable.range_key

  item = jsonencode({
    "config_id"       = { "S" = "ledger-${each.key}" },
    "filters"         = { "S" = "TENANT#LEDGER#PROGRAMID#0000#EVENTTYPEID#${each.key}" },
    "org_id"          = { "S" = "LEDGER" },
    "description"     = { "S" = each.value.description },
    "level"           = { "S" = "platform" },
    "enable"          = { "BOOL" = true },
    "version"         = { "N" = "3" },
    "processing_code" = { "S" = each.key },
    "created_at"      = { "S" = timestamp() },
    "updated_at"      = { "S" = timestamp() },
    "scripts" = { "L" : [
      {
        "M" : {
          "expression" : { "S" : "Amounts.${each.value.balance}" },
          "script_id" : { "N" : each.key },
          "description" : { "S" : "${each.value.description} - regular" },
          "flow" : { "S" : "regular" },
        }
      },
      {
        "M" : {
          "expression" : { "S" : "Amounts.${each.value.balance}" },
          "script_id" : { "N" : each.key },
          "description" : { "S" : "${each.value.description} - migration" },
          "flow" : { "S" : "migration" },
        }
      },
      {
        "M" : {
          "expression" : { "S" : "Amounts.${each.value.balance}" },
          "script_id" : { "N" : each.key },
          "description" : { "S" : "${each.value.description} - balances" },
          "flow" : { "S" : "balances" },
        }
      }
    ] }
  })
}
