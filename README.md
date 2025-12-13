# 🎨 Art Interface
A Web-Based Frontend for the Art Decoder Project

This project extends the original art-decoder tool by adding a web interface that allows artists to encode and decode ASCII art through a browser — no command line required.
It was built to help Chris, an artist who wanted a simpler, more visual way to generate text-based artwork.


## 🌐 Features
✔ Decode Mode

Enter encoded strings such as:

ABC[10 D]EFG

Output:

ABCDDDDDDDDDDEFG


✔ Encode Mode

Enter raw ASCII art and receive encoded output:

@@@___@@

Output:

[3 @][3 _][2 @]


✔ Multi-Line Support

The interface can encode and decode multiple lines at once.

✔ Beautiful UI

Uses HTML + CSS to create a clean, artist-friendly interface.

✔ HTTP Status Feedback

The interface clearly displays the latest HTTP response code, for example:

202 Accepted (Success)

400 Bad Request (Error in input)



## Run locally ( Installation )

1. Ensure Go is installed.

2. Clone Project https://gitea.kood.tech/kelvinufiobor/decoder

3. From the terminal run: go run .

4. Open your browser to: http://localhost:8080


## 📡 API Endpoints
GET /

Returns the main page with the text input and buttons.
Returns status: 200 OK

POST /decoder

Handles decoding OR encoding depending on the selected mode.

Returns:


| Condition                | Meaning                                           | Status              |
| ------------------------ | ------------------------------------------------- | ------------------- |
| Valid decode             | Input expanded successfully                       | **202 Accepted**    |
| Valid encode             | ASCII encoded into bracket format                 | **202 Accepted**    |
| Malformed encoded string | Square bracket error, bad number, missing pattern | **400 Bad Request** |



## 🧰 Interface Details

The webpage includes:

A textarea for input

Radio buttons:

Decode

Encode

A Generate button

A result section showing:

The decoded or encoded output

The HTTP response code

All powered by HTML templates and Go


## ❤️ About the Project

This interface was built to make ASCII art more accessible for artists.
It transforms a command-line tool into a visual, friendly, easy-to-use experience — perfect for Chris and anyone else who loves ASCII art.



## 🧑‍💻 Author
Kelvin Ufiobor
KOOD/SISU Go programming projects.