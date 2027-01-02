#include <stdio.h>
#include <string.h>
#include <unistd.h>
#include <wsserver/ws.h>

#include "actors/actors.h"
#include "cmds/cmds.h"
#include "config.h"


// callback declarations
void onopen(ws_cli_conn_t client);
void onclose(ws_cli_conn_t client);
void onmessage(
  ws_cli_conn_t client,
  const unsigned char *msg,
  uint64_t size,
  int type
);


// program entry point
int main(void) {
  // initialize actors
  ActorCreate(&ConnActor, &ConnActorState, &ConnActorHandler);
  ActorCreate(&SpeakerActor, &SpeakerActorState, &SpeakerActorHandler);

  // start the socket and enter the main loop
  ws_socket(&(struct ws_server) {
    .host          = HOST,
    .port          = PORT,
    .thread_loop   = 0, // since this is 0, this is blocking
    .timeout_ms    = 1000,
    .evs.onopen    = &onopen,
    .evs.onclose   = &onclose,
    .evs.onmessage = &onmessage
  });

  return 0;
}


// startup/shutdown callbacks
void onopen(ws_cli_conn_t client) {
  ConnActorMsg msg = ConnActorAdd(client); int ret;
  ActorSend(&ConnActor, &msg, &ret);
  if (ret != 0)
    printf("Could not add connection, connection already exists at %d\n", ret);
}
void onclose(ws_cli_conn_t client) {
  ConnActorMsg msg = ConnActorRem(client); int ret;
  ActorSend(&ConnActor, &msg, &ret);
  if (ret != 0)
    printf("Could not remove connection, connection not saved\n");
}


// handler upon receiving a message
void onmessage(
  ws_cli_conn_t client,
  const unsigned char *msg,
  uint64_t size,
  int type
) {
  const char* path = ws_getpath(client);

  if (strlen(path) == 1 && path[0] == '/') {
    // core cmd
    if (type != WS_FR_OP_TXT) {
      printf("Commands must be text!");
      return;
    }

    // TODO: more errors and send out 404s
    if (ProcessCmd(client, msg, size) != 0) {
      printf("Could not process command!");
      return;
    }
  } else {
    // (potentially) a voice packet

    // TODO: send 404 back to client if not a valid voice route
    // check if it is a voice command
    if (type != WS_FR_OP_BIN) {
      printf("Voice packets must be binary!\n");
      return;
    }

    if (strlen(path) < 13) {
      // 13 because "/game/.+/voice" must be 13 characters or more
      printf("Unknown route");
      return;
    }

    // check for starting "/game/"
    const char *cmpStr = "/game";
    for (int i = 0; i < strlen(cmpStr); i++) {
      if (path[i] != cmpStr[i]) {
        printf("Unknown route");
        return;
      }
    }

    // check for ending "/voice" or "/voice/"
    if (path[strlen(path) - 1] == '/') cmpStr = "/voice/";
    else                               cmpStr = "/voice";
    for (int i = 0; i < strlen(cmpStr); i++) {
      if (path[strlen(path) - 1 - i] != cmpStr[strlen(cmpStr) - 1 - i]) {
        printf("Unknown route");
        return;
      }
    }

    // TODO: check if voice path has been registered


    printf("Voice route");
  }
}
