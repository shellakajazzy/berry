#include <cjson/cJSON.h>
#include <wsserver/ws.h>

#include "../actors/actors.h"

int voiceSpeakersRegister(
  ws_cli_conn_t client,
  cJSON* command, cJSON* game, cJSON* data
) {
  // validate JSON
  cJSON* speakers = cJSON_GetObjectItemCaseSensitive(data, "speakers");
  if (speakers == NULL || cJSON_IsArray(speakers) == false) return 1;

  const cJSON* speaker = NULL;
  cJSON_ArrayForEach(speaker, speakers) {
    if (cJSON_IsObject(speaker) == false) return 1;
    cJSON* id = cJSON_GetObjectItemCaseSensitive(speaker, "id");
    if (cJSON_IsNumber(id) == false) return 1;
    cJSON* name = cJSON_GetObjectItemCaseSensitive(speaker, "name");
    if (cJSON_IsString(name) == false) return 1;
  }

  // register speakers
  speaker = NULL;
  cJSON_ArrayForEach(speaker, speakers) {
    cJSON* id = cJSON_GetObjectItemCaseSensitive(speaker, "id");
    cJSON* name = cJSON_GetObjectItemCaseSensitive(speaker, "name");

    int ret;
    SpeakerActorMsg msg = SpeakerActorReg(
      name->valuestring,
      game->valuestring,
      id->valueint
    );
    ActorSend(&SpeakerActor, &msg, &ret);
  }

  return 0;
}
