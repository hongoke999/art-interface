# art-interface

## Project Overview

A web-based interface for the `shapes-decoder` project, allowing users to input encoded text and see decoded ASCII/text-based art.

## HTTP Endpoints

| Method | Endpoint   | Description                                      |
| ------ | ---------- | ------------------------------------------------ |
| GET    | `/`        | Serves the main web page                         |
| POST   | `/decoder` | Accepts encoded input and returns decoded output |

## Installation

1. Clone the repository:
   ```sh
   git clone https://gitea.koodsisu.fi/chakahongoke/art-interface.git
   cd art-interface
   ```

---

## **4️⃣ Draft UI Wireframe**

📌 **Goal:** Sketch out how the web interface should look.

✏️ **Basic UI Elements:**

- **Text input field** for encoded text.
- **"Generate" button** to send input to the decoder.
- **Output area** to display the decoded artwork.

**📝 Wireframe Sketch (Text-based)**

✏️ **Update `README.md` with UI plan:**

```md
## UI Design Plan

The interface will have:

- A text input for entering encoded text.
- A "Generate" button to send input to the server.
- An output area to display decoded ASCII/text art.
```
