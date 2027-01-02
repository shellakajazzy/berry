// actors are concurrent processes that contain a mutable state accessible
// from other processes and controlled entirely through messages
#ifndef ACTORS_H
#define ACTORS_H


#include <pthread.h>

// include actor headers so that we only have to include this header
#include "connections.h"
#include "speakers.h"


typedef struct Actor {
  // the state is a thread containing mutable information about the actor
  // to avoid race conditions, the state's shared memory is contorlled through
  // a mutex
  void* (*State)(void*);
  void* StateMem;
  pthread_t StateThread;
  pthread_mutex_t StateLock;

  // handlers take in messages and perform operations on the state,
  // potentially returning a value
  // additionally, it is the responsibility of the handler to manage the mutex
  // associated with the state thread
  void (*Handler)(pthread_mutex_t, void*, void*, void*);
} Actor;


// sending a message to an actor is simply wrapping calling the handler
void ActorSend(Actor* actor, void* msg, void* ret) {
  actor->Handler(actor->StateLock, actor->StateMem, (void*)msg, (void*)ret);
  return;
}


// creating an actor is simply assigning the state and handler
void ActorCreate(
  Actor* actor,
  void* (*state)(void*),
  void (*handler)(pthread_mutex_t, void*, void*, void*)
) {
  actor->State = state;
  actor->Handler = handler;

  actor->StateMem = NULL;

  // we are actually passing the pointer to the state memory void pointer to
  // the state function because we want to be able to change what the state
  // memory points to when initializing the actor
  pthread_create(&actor->StateThread, NULL, actor->State, &actor->StateMem);
  pthread_mutex_init(&actor->StateLock, NULL);

  return;
}


// global actor variables
Actor ConnActor;
Actor SpeakerActor;

#endif // ACTORS_H
