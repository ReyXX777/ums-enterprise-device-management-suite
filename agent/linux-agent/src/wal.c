#include "wal.h"
#include <sqlite3.h>
#include <stdio.h>
static sqlite3* db=NULL;
int wal_open(const char* path){
  if(sqlite3_open(path,&db)!=SQLITE_OK) return -1;
  sqlite3_exec(db,"PRAGMA journal_mode=WAL;",0,0,0);
  sqlite3_exec(db,"CREATE TABLE IF NOT EXISTS wal_commands(command_id TEXT PRIMARY KEY, seq INT, payload TEXT); CREATE TABLE IF NOT EXISTS telemetry_buf(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT);",0,0,0);
  return 0;
}
int wal_enqueue_command(const char* id,int seq,const char* p){ char sql[2048]; snprintf(sql,sizeof(sql),"INSERT OR REPLACE INTO wal_commands VALUES('%s',%d,'%s');",id,seq,p); return sqlite3_exec(db,sql,0,0,0); }
int wal_clear_command(const char* id){ char sql[512]; snprintf(sql,sizeof(sql),"DELETE FROM wal_commands WHERE command_id='%s';",id); return sqlite3_exec(db,sql,0,0,0); }
int wal_buffer_telemetry(const char* p){ char sql[2048]; snprintf(sql,sizeof(sql),"INSERT INTO telemetry_buf(payload) VALUES('%s');",p); return sqlite3_exec(db,sql,0,0,0); }
void wal_close(void){ if(db) sqlite3_close(db); db=NULL; }
