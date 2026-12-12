# Rancangan Multi-DFA (Lexical Analyzer) — Potongan Kode C++

## 1. Prioritas Modul Multi-DFA & 7 Token Terminal
1. `dfaVariable` $\rightarrow$ `VAR`
2. `dfaInteger` $\rightarrow$ `INT_LIT`
3. `dfaAssignOp` $\rightarrow$ `ASSIGN`
4. `dfaArithOp` $\rightarrow$ `ARITH_OP`
5. `dfaDelimiter` $\rightarrow$ `LPAREN`, `RPAREN`, `SEMI`

---

## 2. Modul 1: `dfaVariable` (`VAR`)
```mermaid
flowchart LR
    start([start]) --> q0
    q0 -->|"a-z, A-Z, _"| q1((q1 VAR))
    q0 -->|"0-9, simbol lain"| q_dead
    q1 -->|"a-z, A-Z, 0-9, _"| q1
    q1 -->|"simbol lain"| q_dead
    q_dead -->|"semua input"| q_dead
```

| State | `a-z`, `A-Z`, `_` | `0-9` | Simbol Lain | Status |
| :--- | :---: | :---: | :---: | :--- |
| `-> q0` | `q1` | `q_dead` | `q_dead` | Initial |
| `*q1` | `q1` | `q1` | `q_dead` | Final (`VAR`) |
| `q_dead` | `q_dead` | `q_dead` | `q_dead` | Dead State |

---

## 3. Modul 2: `dfaInteger` (`INT_LIT`)
```mermaid
flowchart LR
    start([start]) --> q0
    q0 -->|"0-9"| q1((q1 INT_LIT))
    q0 -->|"non-digit"| q_dead
    q1 -->|"0-9"| q1
    q1 -->|"non-digit"| q_dead
    q_dead -->|"semua input"| q_dead
```

| State | `0-9` | Non-Digit | Status |
| :--- | :---: | :---: | :--- |
| `-> q0` | `q1` | `q_dead` | Initial |
| `*q1` | `q1` | `q_dead` | Final (`INT_LIT`) |
| `q_dead` | `q_dead` | `q_dead` | Dead State |

---

## 4. Modul 3: `dfaAssignOp` (`ASSIGN`)
```mermaid
flowchart LR
    start([start]) --> q0
    q0 -->|"="| q1((q1 ASSIGN))
    q0 -->|"selain ="| q_dead
    q1 -->|"semua input"| q_dead
    q_dead -->|"semua input"| q_dead
```

| State | `=` | Karakter Lain | Status |
| :--- | :---: | :---: | :--- |
| `-> q0` | `q1` | `q_dead` | Initial |
| `*q1` | `q_dead` | `q_dead` | Final (`ASSIGN`) |
| `q_dead` | `q_dead` | `q_dead` | Dead State |

---

## 5. Modul 4: `dfaArithOp` (`ARITH_OP`)
```mermaid
flowchart LR
    start([start]) --> q0
    q0 -->|"+, -, *, /"| q1((q1 ARITH_OP))
    q0 -->|"karakter lain"| q_dead
    q1 -->|"semua input"| q_dead
    q_dead -->|"semua input"| q_dead
```

| State | `+`, `-`, `*`, `/` | Karakter Lain | Status |
| :--- | :---: | :---: | :--- |
| `-> q0` | `q1` | `q_dead` | Initial |
| `*q1` | `q_dead` | `q_dead` | Final (`ARITH_OP`) |
| `q_dead` | `q_dead` | `q_dead` | Dead State |

---

## 6. Modul 5: `dfaDelimiter` (`LPAREN`, `RPAREN`, `SEMI`)
```mermaid
flowchart LR
    start([start]) --> q0
    q0 -->|"("| q1((q1 LPAREN))
    q0 -->|" ) "| q2((q2 RPAREN))
    q0 -->|";"| q3((q3 SEMI))
    q0 -->|"karakter lain"| q_dead
    q1 -->|"semua input"| q_dead
    q2 -->|"semua input"| q_dead
    q3 -->|"semua input"| q_dead
    q_dead -->|"semua input"| q_dead
```

| State | `(` | `)` | `;` | Karakter Lain | Status |
| :--- | :---: | :---: | :---: | :---: | :--- |
| `-> q0` | `q1` | `q2` | `q3` | `q_dead` | Initial |
| `*q1` | `q_dead` | `q_dead` | `q_dead` | `q_dead` | Final (`LPAREN`) |
| `*q2` | `q_dead` | `q_dead` | `q_dead` | `q_dead` | Final (`RPAREN`) |
| `*q3` | `q_dead` | `q_dead` | `q_dead` | `q_dead` | Final (`SEMI`) |
| `q_dead` | `q_dead` | `q_dead` | `q_dead` | `q_dead` | Dead State |