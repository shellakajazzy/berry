// this actor stores speakers and their current buffer of little endian float32
// audio data
// additionally, the actor function runs a loop that constantly checks when the
// buffer meets the criteria to send to the SST transcriber in order to add to
// the context actor


#include <datatype99.h>
#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>


// memory state type
#define MAXSPEAKERS 64
typedef struct {
  size_t len;

  // need a lock because completed snippits need to be processed after a
  // certain amount of time
  pthread_mutex_t lock;

  // 0 to keep the process alive, 1 to break out of the infinite loop, 2 to
  // complete the handshake with the handler
  uint8_t process;

  // arrays to save
  char     speakerNames[MAXSPEAKERS][128];
  char     gameNames[MAXSPEAKERS][128];
  uint16_t speakerIds[MAXSPEAKERS];

  // the buffers are heap allocated because they are meant to be msasive byte
  // arrays that would exceed the stack limit and I want to dynamically
  // allocate/free them whenever a speaker is registered/unregistered
  size_t   bufLens[MAXSPEAKERS];
  uint8_t* bufs[MAXSPEAKERS];
} SpeakerActorStateType;

// state function
void *SpeakerActorState(void* stateMem) {
  // initialize state memory
  void** stateVoid = stateMem;
  *stateVoid = malloc(sizeof(SpeakerActorStateType));
  SpeakerActorStateType* state = (SpeakerActorStateType*)(*stateVoid);

  // ensure initial values are set
  state->len = 0;
  state->process = 0;
  for (size_t i = 0; i < MAXSPEAKERS; i++) state->bufs[i] = NULL;

  // needs to be destroyed by the handler
  pthread_mutex_init(&state->lock, NULL);

  // keep alive / process completed snippets
  while (state->process == 0) {
    if (state->process != 0) break;

    // TODO: send buffer to context actor to transcribe with STT
    pthread_mutex_lock(&state->lock);
    pthread_mutex_unlock(&state->lock);
  }

  // complete shutdown handshake with handler
  state->process = 2;

  return NULL;
}


// helper functions
static int findFromIdAndGame(
  SpeakerActorStateType* state,
  uint16_t id, char* game
) {
  for (size_t i = 0; i < state->len; i++) {
    if (state->speakerIds[i] == id && state->gameNames[i] == game) return i;
  }

  return -1;
}


// message type sent to the handler
datatype(
  SpeakerActorMsg,
  (SpeakerActorReg,   char*, char*, uint16_t),
  (SpeakerActorUnreg, char*, uint16_t),
  (SpeakerActorRec,   char*, uint16_t, size_t, uint8_t*),
  (SpeakerActorShutdown)
);

// handler function
void SpeakerActorHandler(
  pthread_mutex_t lock,
  void* stateMem,
  void* msgVoid,
  void* ret
) {
  SpeakerActorStateType* state = (SpeakerActorStateType*)stateMem;
  SpeakerActorMsg* msg = (SpeakerActorMsg*)msgVoid;

  pthread_mutex_lock(&lock);
  match(*msg) {
    of(SpeakerActorReg, name, game, id) {
      pthread_mutex_lock(&state->lock);
      // TODO: bounds checking
      int idx = findFromIdAndGame(state, *id, *game);
      if (idx <= -1) {
        // the first free speaker is what will be used, because when
        // unregistering speakers, we just set the buffer to NULL
        size_t freeIdx = state->len;
        for (size_t i = 0; i < state->len; i++) {
          if (state->bufs[i] != NULL) continue;
          freeIdx = i;
          break;
        }

        // register correct values for the speaker
        strcpy(state->speakerNames[freeIdx], (const char*)*name);
        strcpy(state->gameNames[freeIdx], (const char*)*game);
        state->speakerIds[freeIdx] = *id;
        // 48000 kHz * 4 bytes in float32 * 60 second buffer,
        // this is around 11.5 MB per speaker, maximum 737.28 MB if all speakers
        // are registered (hopefully won't happen, clients should unregister)
        state->bufLens[freeIdx] = 0;
        state->bufs[freeIdx] = (uint8_t*)malloc(48000 * 4 * 60);
        state->len++;

        *(int *)ret = 0;
      } else {
        // registering a user that already exists just updates their name
        strcpy(state->speakerNames[idx], (const char*)*name);
        *(int *)ret = 0;
      }
      pthread_mutex_unlock(&state->lock);
    }
    of(SpeakerActorUnreg, game, id) {
      pthread_mutex_lock(&state->lock);
      int idx = findFromIdAndGame(state, *id, *game);
      if (idx <= -1) {
        *(int *)ret = 1;
      } else {
        free(state->bufs[idx]);
        state->bufLens[idx] = 0;
        state->bufs[idx] = NULL;

        *(int *)ret = 0;
      }
      pthread_mutex_unlock(&state->lock);
    }

    of(SpeakerActorRec, game, id, samplesLen, samples) {
      pthread_mutex_lock(&state->lock);
      int idx = findFromIdAndGame(state, *id, *game);
      if (idx <= -1) {
        *(int *)ret = 1;
      } else {
        // TODO: bounds checking
        memcpy(&state->bufs[state->bufLens[idx]], *samples, *samplesLen);
        state->bufLens[idx] += *samplesLen;
      }
      pthread_mutex_unlock(&state->lock);
    }

    of(SpeakerActorShutdown) {
      // finish the state thread
      pthread_mutex_lock(&state->lock);
      state->process = 1;

      // wait for handshake to be completed
      while (state->process != 2) {}

      // cleanup buffers
      for (size_t i = 0; i < MAXSPEAKERS; i++) {
        if (state->bufs[i] != NULL) free(state->bufs[i]);
      }

      // cleanup state
      pthread_mutex_unlock(&state->lock);
      pthread_mutex_destroy(&state->lock);
      free(state);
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


// global
