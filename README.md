# 🚀 blockchain-p2p

A simple, educational implementation of a **Blockchain Node** built with **Go**, featuring a **Peer-to-Peer (P2P)** network architecture and a RESTful API for interaction. This project focuses on clarity and demonstrating the fundamental concepts of distributed ledger technology and network consensus.

---

## ✨ Features

This project implements the essential components required for a functional blockchain node and P2P network:

* **⛓️ Immutable Blockchain:** Stores transactions in a sequence of cryptographically linked blocks.
* **🤝 Peer-to-Peer Networking:** Uses a P2P protocol to discover and communicate with other nodes.
* **🔗 Chain Synchronization:** Logic to handle new blocks and ensure the local chain is the longest and most valid in the network.
* **⛏️ Proof-of-Work (PoW):** Basic PoW mechanism to secure the chain and control block creation.
* **💰 Transaction Pool:** A memory pool for pending transactions before they are included in a block.
* **🌐 RESTful API:** Provides endpoints for interacting with the node, such as viewing the chain, adding transactions, and checking node status.

---

## 🛠️ Built With

* **Primary Language:** **Go** (Golang)
* **Networking:** ( `net` package, or a library like `libp2p`)
* **Serialization:** (`encoding/json` or `protobuf`)

---

## 🏗️ Project Structure

The repository follows a standard Go project layout, using the **CMD, PKG, and Internal** structure:

| Directory | Purpose |
| :--- | :--- |
| `cmd/node` | Contains the entry point (`main.go`) for the executable application—the blockchain node itself. |
| `internal` | Private application code that is not intended to be imported by external applications. This is where most of the core blockchain logic resides. |
| `pkg/api` | Public library code for handling the RESTful API and communication interfaces that other projects might import. |
| `go.mod` | Defines the module path and external dependencies. |

---

## ⚙️ Getting Started

Follow these instructions to get a copy of the project up and running on your local machine.

### Prerequisites

You must have **Go** installed on your system.

* [**Go Installation Guide**](https://go.dev/doc/install) (Requires Go 1.18+ or later)

### Installation

1.  **Clone the repository:**
    ```bash
    git clone [https://github.com/Lewi217/blockchain-p2p.git](https://github.com/Lewi217/blockchain-p2p.git)
    cd blockchain-p2p
    ```

2.  **Download Dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Build the Node executable:**
    ```bash
    go build -o node ./cmd/node
    ```

---

## 🚀 Usage

### Running a Single Node

To start a single instance of the blockchain node:

```bash
./node start --port 8080 --peer ""
```

Running a P2P Network (Multiple Nodes)
To simulate a distributed network, you need to start multiple nodes and have them connect to each other.

1. Start the Bootstrap Node (Node A):

Start the first node on a specific port (e.g., 8080) with no initial peer.

./node start --port 8080 --peer ""
### Output will show Node A's unique ID and listening address.

2. Start a Second Node (Node B) and connect to Node A:

Start the second node on a different port (e.g., 8081) and provide the network address of Node A as a peer.

./node start --port 8081 --peer "127.0.0.1:8080"

3. Interact with the API:

The node will expose its API for external interaction.

4.Postman Document Collection

**[Postman Docs](https://documenter.getpostman.com/view/32744104/2sB3WtrdfG)**.

### 🤝 Contributing
Contributions are what make the open-source community an amazing place to learn, inspire, and create. Any contributions you make are greatly appreciated.

Fork the Project

Create your Feature Branch  ``` (git checkout -b feature/AmazingFeature)```

Commit your Changes ```(git commit -m 'feat: Add some AmazingFeature')```

Push to the Branch ```(git push origin feature/AmazingFeature)```

Open a Pull Request

📜 License
Distributed under the MIT License. See ```LICENSE``` for more information.
