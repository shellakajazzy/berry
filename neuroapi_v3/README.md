# Neuro API V3
This is my 3rd attempt at implementing the [Neuro API specification](https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md).
Here, I am implementing [the core spec](https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md) as well as the [voice chat spec](https://github.com/VedalAI/neuro-sdk/blob/main/API/VOICE_CHAT.md).

I am C and the following libraries:
- [datatype99](https://github.com/Hirrolot/datatype99) : for algebraic datatypes, makes actors very nice (Hirrolot is the GOAT)
- [cJSON](https://github.com/DaveGamble/cJSON)         : for JSON parsing in messages
- [wsServer](https://blog.theldus.moe/wsServer/)       : for managing a WebSocket server with C (also why this is licensed under GPLv3)
  - Need to compile my custom fork that simply implements the ability to get the path of the request's URL:
    ```sh
    git submodule init
    cd wsServer
    make
    sudo make install
    ```
