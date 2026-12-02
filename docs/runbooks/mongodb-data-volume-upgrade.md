# Runbook: MongoDB data-volume upgrade to 8.2.12

Accepted with [ADR-P-009](../adr/0009-mongodb-8-2-pin.md). This runbook is the path for an existing data volume. It is not a claim that any volume was upgraded from this repository. This repository has no MongoDB data directory.

Sources checked 2026-12-02:

- [Upgrade a standalone to 8.0](https://www.mongodb.com/docs/manual/release-notes/8.0-upgrade-standalone/)
- [Upgrade a replica set to 8.0](https://www.mongodb.com/docs/manual/release-notes/8.0-upgrade-replica-set/)
- [setFeatureCompatibilityVersion](https://www.mongodb.com/docs/manual/reference/command/setfeaturecompatibilityversion/)
- [Versions and upgrade paths](https://www.mongodb.com/docs/mongodb-versions/)

## Rules that do not change

1. Take a backup before the first binary change and keep it until the new feature compatibility version has burned in. A logical dump and a filesystem snapshot of the data volume are both appropriate. Restore the backup on a copy before touching the only copy of the data.
2. Upgrade one major release at a time. From 6.0 the order is **6.0 → 7.0 → 8.0**. The 8.0 upgrade documents require a 7.0-series deployment. Do not point a 6.0 data volume at 8.2 binaries.
3. After 8.0 is stable at feature compatibility `"8.0"`, move to 8.2 binaries and only then set feature compatibility to `"8.2"`. 8.0 to 8.2 is a minor step on the 8.x line, not a substitute for the missing majors.
4. Binary upgrade and feature compatibility are separate. Leave the previous feature compatibility in place for a burn-in period so a downgrade is still possible. Raising feature compatibility enables on-disk formats the previous binaries cannot read.
5. `setFeatureCompatibilityVersion` runs on the `admin` database with `confirm: true`. On a replica set, run it on the primary with a majority of data-bearing members available. On a sharded cluster, run it on `mongos`. The command is safe to retry if it stops before finishing.
6. Do not run `setFeatureCompatibilityVersion` while an initial sync is in progress. The sync restarts.

## Check and set feature compatibility

Read the current value from each member you are about to upgrade:

```javascript
db.adminCommand({ getParameter: 1, featureCompatibilityVersion: 1 })
```

Before replacing 7.0 binaries with 8.0 binaries, every member must already report `"7.0"`. If it does not:

```javascript
db.adminCommand({ setFeatureCompatibilityVersion: "7.0", confirm: true })
```

After the 8.0 binaries have burned in:

```javascript
db.adminCommand({ setFeatureCompatibilityVersion: "8.0", confirm: true })
```

After the 8.2 binaries have burned in:

```javascript
db.adminCommand({ setFeatureCompatibilityVersion: "8.2", confirm: true })
```

The same shape applies to the 6.0 → 7.0 step, with `"6.0"` before the binary change and `"7.0"` after burn-in. Confirm the exact prerequisite in the upgrade notes for that major before running it.

## Order of work for one major

1. Backup, and prove the backup restores.
2. Confirm feature compatibility is the version you are leaving.
3. Upgrade binaries. For a replica set, upgrade secondaries, step down the primary, then upgrade the former primary. For a standalone, shut down, replace the binaries, and start again.
4. Confirm `mongod --version` is the new series.
5. Leave feature compatibility unchanged during burn-in.
6. Set feature compatibility to the new version only when a downgrade is unlikely.
7. Repeat for the next release in the path. Stop at 8.2.12.

## What this runbook does not do

It does not start a database, attach a volume, or change a compose file. Those steps belong to the repository that owns the data, on a copy of that data, after this path.
