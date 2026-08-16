#!/bin/bash
# mongo-init.sh

# These environment variables are set in your StatefulSet
# They come from your secrets via Kustomize
ROOT_USER="$MONGO_INITDB_ROOT_USERNAME"
ROOT_PASS="$MONGO_INITDB_ROOT_PASSWORD"
DB_NAME="$DB_NAME"               # you set this to "colordb"
APP_USER="$DB_USER"
APP_PASS="$DB_PASSWORD"

# Wait for MongoDB to start (optional but safe)
sleep 2

# Use mongosh with root credentials to create the app user
mongosh --host localhost --username "$ROOT_USER" --password "$ROOT_PASS" --authenticationDatabase admin <<EOF
  const dbName = "$DB_NAME";
  const appUser = "$APP_USER";
  const appPass = "$APP_PASS";

  db = db.getSiblingDB(dbName);
  const userExists = db.getUser(appUser);
  if (!userExists) {
    db.createUser({
      user: appUser,
      pwd: appPass,
      roles: [{ role: "readWrite", db: dbName }]
    });
    print("✅ User " + appUser + " created for " + dbName);
  } else {
    print("ℹ️ User " + appUser + " already exists, skipping");
  }
EOF