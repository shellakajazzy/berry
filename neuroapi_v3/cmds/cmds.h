// these are commands from the specification
#ifndef CMDS_H
#define CMDS_H


#include <cjson/cJSON.h>
#include <string.h>
#include <wsserver/ws.h>

#include "voicestart.h"


typedef struct {
  const char CmdName[128];
  int (*CmdFunc)(ws_cli_conn_t, cJSON*, cJSON*, cJSON*);
} Cmd;

#define CMDSLEN 1
Cmd Cmds[CMDSLEN] = {
  {"voice/start", &voiceStart}
};

int ProcessCmd(
  ws_cli_conn_t client,
  const unsigned char* msg,
  uint64_t size
) {
  // get JSON and validate
  cJSON *json = cJSON_ParseWithLength((const char*)msg, size);
  if (cJSON_IsInvalid(json) == true) {
     cJSON_Delete(json);
     return 1; 
  }

  // MUST contain "command" and "game" fields and they must be strings
  cJSON *command = cJSON_GetObjectItemCaseSensitive(json, "command");
  if (command == NULL || cJSON_IsString(command) == false) {
    cJSON_Delete(json);
    return 1;
  }
  cJSON *game = cJSON_GetObjectItemCaseSensitive(json, "game");
  if (command == NULL || cJSON_IsString(command) == false) {
    cJSON_Delete(json);
    return 1;
  }

  // might potentially contain the "data" field, and it must be an object
  cJSON *data = cJSON_GetObjectItemCaseSensitive(json, "data");

  // go through the commands
  for (int i = 0; i < CMDSLEN; i++) {
    if (strcmp(Cmds[i].CmdName, command->valuestring) == 0) {
      int err = Cmds[i].CmdFunc(client, command, game, data);

      cJSON_Delete(json);
      return err;
    }
  }

  // returns 1 on success
  cJSON_Delete(json);
  return 1;
}

#endif // CMDS_H
