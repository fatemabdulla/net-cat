# Net-Cat



## what does the project want?

make a similar version of 'net cat', the one used in linux. 


we must create a group chat with the following features: 


- DONE -- TCP connection between server and multiple clients (relation of 1 to many).
- DONE -- A name requirement to the client.
- DONE -- Control connections quantity.
- DONE -- Clients must be able to send messages to the chat.
- Do not broadcast EMPTY messages from a client.
- DONE -- Messages sent, must be identified by the time that was sent and the user name of who sent the message, example : `[2020-01-20 15:48:41][client.name]:[client.message]`
- DONE -- If a Client joins the chat, all the previous messages sent to the chat must be uploaded to the new Client.
- DONE -- If a Client connects to the server, the rest of the Clients must be informed by the server that the Client joined the group.
- DONE -- If a Client exits the chat, the rest of the Clients must be informed by the server that the Client left.
- DONE -- All Clients must receive the messages sent by other Clients.
- DONE -- If a Client leaves the chat, the rest of the Clients must not disconnect.
- DONE -- If there is no port specified, then set as default the port 8989. Otherwise, program must respond with usage message: `[USAGE]: ./TCPChat $port`