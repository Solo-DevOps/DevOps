# Azure VM

The application runs on a virtual machine in Azure.

| | |
|---|---|
| Public IP (static) | `4.165.103.251` |
| Region | Sweden Central (`swedencentral`) |
| Size | `Standard_B1s` (1 vCPU, 1 GB RAM) |
| OS | Ubuntu 24.04 LTS |
| Resource group | `whoknows-rg` |
| Admin user | `azureuser` (SSH key only) |
| Open ports | 22 (SSH), 80 (HTTP) |

## Create the VM

Requirements:

- [Azure CLI](https://learn.microsoft.com/en-us/cli/azure/install-azure-cli): `winget install -e --id Microsoft.AzureCLI`
- Logged in: `az login`
- An SSH key pair: `ssh-keygen -t ed25519`. The public key (`id_ed25519.pub`) goes on the server; the private key never leaves your computer.

Then run from the repository root in PowerShell:

```powershell
./infra/azure/create_vm.ps1
```

The script:

1. Registers the resource providers the subscription needs (Compute, Network, Storage).
2. Creates the resource group.
3. Creates the VM with a **static** public IP (Standard SKU), SSH key login only (password login disabled) and a network security group (NSG) that allows SSH.
4. Opens port 80 for HTTP.

## Connect

```powershell
ssh azureuser@4.165.103.251
```

To use `ssh whoknows` instead, add this to `~/.ssh/config`:

```
Host whoknows
    HostName 4.165.103.251
    User azureuser
    IdentityFile ~/.ssh/id_ed25519
```

## Verify the setup

Password login is disabled (run on the VM):

```bash
sudo sshd -T | grep -E "passwordauthentication|pubkeyauthentication"
# passwordauthentication no
# pubkeyauthentication yes
```

Only ports 22 and 80 are open (run locally):

```powershell
az network nsg rule list --resource-group whoknows-rg --nsg-name whoknows-vmNSG -o table
```

## Costs

The subscription is Pay-As-You-Go with a monthly budget and e-mail alerts (forecasted 80 %, actual 100 %) in Cost Management.
The running costs are the VM, its disk and the static IP. Resources that are forgotten keep costing money,
also an empty resource group's IP addresses and disks.

## Tear down

Deletes the VM and everything in the resource group (IP, disk, NSG, network). The static IP is released and cannot be recovered.

```powershell
az group delete --name whoknows-rg --yes --no-wait
```

## Troubleshooting

Problems we ran into when creating the VM:

| Error | Cause | Fix |
|---|---|---|
| `ReadOnlyDisabledSubscription` | The Azure for Students credit had expired | Upgrade the subscription to Pay-As-You-Go and set a budget first |
| Empty result from `az vm list-skus --size Standard_B1s` | The size is not offered to the subscription in that region | `az vm list-skus --location <region> --size Standard_B --all -o table` shows all B sizes and their restrictions; only regions allowed by the subscription's policy can be used (`az policy assignment list`) |
| `QuotaExceeded ... Current Limit: 0` | The subscription has no vCPU quota for that VM family in the region | Check **Quotas → My quotas** (provider Compute) for a family with quota, e.g. `Standard BS Family vCPUs` for `B1s`, or request an increase |
| Quotas page and `az vm list-usage` are empty | The resource providers are not registered after the subscription was re-enabled | `az provider register --namespace Microsoft.Compute` (and Network, Storage) |

To change the size later without losing the static IP:

```powershell
az vm resize --resource-group whoknows-rg --name whoknows-vm --size <new size>
```
