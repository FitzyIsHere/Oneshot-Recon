
# OneShot-Recon Automation

One-Shot Recon is a powerful reconnaissance tool designed to automate various tasks in the domain enumeration and vulnerability scanning process.

**One-shot reconnaissance automation:**  
subdomain discovery → alive probing → vulnerability scan → XSS hunt → endpoint crawl.

## Features

- Subdomain enumeration using Subfinder
- Host probing with Httpx
- Vulnerability scanning with Nuclei
- XSS scanning with Dalfox
- Web crawling with Katana

## Installation

To set up the Recon toolkit, run the following command:

```bash
chmod +x Setup-Recon.sh
./Setup-Recon.sh
go mod init Recon
go mod tidy
go build -ldflags="-s -w" -o Recon Recon.go
```




This script will install all necessary dependencies and tools.

## Usage

To run the Recon toolkit, use the following command:

```bash
./Recon -d <target_domain>
```

Replace `<target_domain>` with the domain you want to target.

## Flags

| Flag         | Default | Description                          |
| ------------ | ------- | ------------------------------------ |
| -d           | (none)  | *Required* – target domain           |
| -t           | 200     | Subfinder threads                    |
| -subfinder   | true    | Toggle subdomain enumeration         |
| -httpx       | true    | Toggle alive host probing            |
| -nuclei      | true    | Toggle nuclei template scanning      |
| -dalfox      | true    | Toggle Dalfox XSS scanning           |
| -katana      | true    | Toggle katana endpoint crawling      |

## Uninstallation

To uninstall the Recon toolkit, run:

```bash
./Uninstall.sh
```


## License

This project is licensed under the GNU General Public License v3.0 (GPLv3). See the LICENSE file for more details.

## Contributing

Contributions are welcome! Please fork the repository and submit a pull request for any improvements or bug fixes.