// this actor stores the clients connected to the WebSocket server


#include <datatype99.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <wsserver/ws.h>


// memory state type
#define MAXCONNS 64
typedef struct {
  size_t        len;
  char          gameNames[MAXCONNS][128];
  ws_cli_conn_t conns[MAXCONNS];
} ConnActorStateType;

// state function
void* ConnActorState(void* stateMem) {
  // initialize state memory
  void** state = stateMem;
  *state = malloc(sizeof(ConnActorStateType));

  // keep alive
  while (stateMem != NULL) {}

  return NULL;
}


// helper functions
static int findFromConn(ConnActorStateType* state, ws_cli_conn_t conn) {
  for (size_t i = 0; i < state->len; i++) {
    if (state->conns[i] == conn) return i;
  }

  return -1;
}


// message type sent to the handler
datatype(
  ConnActorMsg,
  (ConnActorAdd,       ws_cli_conn_t),
  (ConnActorRem,       ws_cli_conn_t),
  (ConnActorFindWConn, ws_cli_conn_t),
  (ConnActorShutdown)
);

// handler function
void ConnActorHandler(
  pthread_mutex_t lock,
  void* stateMem,
  void* msgVoid,
  void* ret
) {
  ConnActorStateType* state = (ConnActorStateType*)stateMem;
  ConnActorMsg* msg = (ConnActorMsg*)msgVoid;

  pthread_mutex_lock(&lock);
  match(*msg) {
    of(ConnActorAdd, conn) {
      // TODO: bounds checking
      int idx = findFromConn(state, *conn);
      if (idx <= -1) {
        state->conns[state->len] = *conn;
        state->len++;

        *(int *)ret = 0;
      } else {
        *(int *)ret = idx;
      }
    }
    of(ConnActorRem, conn) {
      int idx = findFromConn(state, *conn);
      if (idx > -1) {
        // iterate from idx to state->len - 1 because we just need to decrement
        // the values of the connections over by 1
        for (int i = idx; i < state->len - 1; i++) {
          state->conns[i] = state->conns[i + 1];
          memcpy(state->gameNames[i], state->gameNames[i + 1], 128);
        }
        state->len--;

        *(int *)ret = 0;
      } else {
        *(int *)ret = 1;
      }
    }

    of(ConnActorFindWConn, conn) {
      int idx = findFromConn(state, *conn);
      *(int*)ret = idx;
    }

    of(ConnActorShutdown) {
      state = NULL;
      // return early so that the lock can be destroyed
      pthread_mutex_unlock(&lock);
      pthread_mutex_destroy(&lock);
      return;
    }
  }
  pthread_mutex_unlock(&lock);

  return;
}
