# Creates the WhoKnows VM in Azure with a static public IP, SSH key login only
# and a firewall (NSG) that allows only SSH (22) and HTTP (80).
#
# Requirements: Azure CLI (az), logged in with `az login`, and an SSH key
# pair in ~/.ssh (create one with `ssh-keygen -t ed25519`).
#
# Usage (PowerShell):  ./infra/azure/create_vm.ps1

$ErrorActionPreference = "Stop"

$RG = "whoknows-rg"
$LOCATION = "swedencentral"
$VM = "whoknows-vm"
$SIZE = "Standard_B1s"          # 1 vCPU, 1 GB RAM; see README.md for why
$ADMIN_USER = "azureuser"
$SSH_KEY = "$HOME\.ssh\id_ed25519.pub"

# The subscription must be allowed to create these kinds of resources.
foreach ($provider in "Microsoft.Compute", "Microsoft.Network", "Microsoft.Storage") {
    az provider register --namespace $provider --wait
}

az group create --name $RG --location $LOCATION --output table

# --authentication-type ssh disables password login.
# A Standard SKU public IP with static allocation keeps the same address
# across restarts, which the simulator requires.
# az vm create also creates an NSG that only allows SSH (port 22).
az vm create `
    --resource-group $RG `
    --name $VM `
    --image Ubuntu2404 `
    --size $SIZE `
    --admin-username $ADMIN_USER `
    --authentication-type ssh `
    --ssh-key-values $SSH_KEY `
    --public-ip-sku Standard `
    --public-ip-address-allocation static `
    --output table

# Allow HTTP for the application.
az vm open-port --resource-group $RG --name $VM --port 80 --priority 1010 --output table

Write-Host "Public IP:"
az vm show --resource-group $RG --name $VM --show-details --query publicIps --output tsv
