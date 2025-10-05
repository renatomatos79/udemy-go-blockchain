This repository implements blockchain concepts using golang

| Concept         | Description                        | Go Example                 |
| --------------- | ---------------------------------- | -------------------------- |
| **Merkle Tree** | Efficient transaction verification | 1) Recursive hash of pairs |
| **Block**       | Holds transactions + hash link     | 2) Struct with PrevHash    |
| **Wallet**      | Holds keys and address             | 3) ECDSA keypair + SHA256  |
| **Crypto**      | Ensures integrity and authenticity | 4) Sign/verify with ECDSA  |
| **Blockchain**  | Linked list of blocks              | 5) Simple in-memory chain  |
