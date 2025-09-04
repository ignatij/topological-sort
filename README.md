# Topological Sort in Go

This project implements **Topological Sort** using [Kahn’s Algorithm](https://en.wikipedia.org/wiki/Topological_sorting) in **Go**.  
It reads a directed acyclic graph (DAG) from an input file and outputs one valid topological ordering of the nodes.

The implementation guarantees a **deterministic order** by always selecting the lexicographically smallest node when multiple nodes have in-degree 0.

---

## 📖 Problem Description

Given a set of tasks (nodes) and dependencies between them (directed edges), we want to find a valid order to execute all tasks such that:

- Each task appears **after all of its prerequisites**.
- The graph has **no cycles** (must be a DAG).

For example, if task **A** depends on **B**, then **B must appear before A** in the order.

---

## 🛠️ How It Works

The program:

1. Reads edges from a file (`input.txt`) where each line represents a directed edge:
   A C
   B C
   C D
   D E

2. Builds:

- An adjacency list (`graph`)
- An in-degree map (`incoming`)

3. Runs **Kahn’s Algorithm**:

- Start with all nodes that have in-degree `0`.
- Repeatedly remove one node, append it to the result, and decrement in-degree of its neighbors.
- Always choose the lexicographically smallest node when multiple options exist.

4. Detects cycles:

- If the number of nodes in the output order is less than the number of nodes in the graph → **Graph has a cycle**.

---

## 📂 Example

### Input (`input.txt`)

A C
B C
C D
D E

### Output

[A B C D E]

Explanation:

- **A** and **B** can be done first (no dependencies).
- **C** depends on both **A** and **B**.
- **D** depends on **C**.
- **E** depends on **D**.

---

## ▶️ Run the Program

1. Make sure you have Go installed (`go version`).
2. Clone the repo and prepare an `input.txt` file.
3. Run:
   ```bash
   go run main.go
   ```
