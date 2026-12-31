#include <stdio.h>
#include <unistd.h>
#include <wsserver/ws.h>

#include "actors/actors.h"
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
  char *cli;
  cli = ws_getaddress(client);
  printf("I have received a message %s (%zu), from: %s\n", msg, size, cli);

  sleep(2);
  ws_sendframe_txt(client, "hello");
  sleep(2);
  ws_sendframe_txt(client, "world");
}
