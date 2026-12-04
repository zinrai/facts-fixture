# facts-fixture

facts-fixture writes the record files of thousands of fake hosts from those
of one real host, to load an inventory such as
[facts-inventory](https://github.com/zinrai/facts-inventory) the way that
many real hosts would. It writes files only: send them as the inventory
takes records, one directory per host, with the client the real hosts use.

It is a test tool: run it against an inventory you can throw away.

## Installation

Download the binary from
[Releases](https://github.com/zinrai/facts-fixture/releases).

## Usage

Take the files of one real host as the template, with any producers:

```bash
$ mkdir template
$ sudo hostfacts > template/hostfacts.jsonl
$ hostfacts-dpkg > template/hostfacts-dpkg.jsonl
```

Write one host for each name in `names.txt`, each with its own serials,
MAC addresses and IP addresses, into `day1/<name>/`:

```bash
$ facts-fixture -template template -out day1 -names names.txt -seed lab \
    -unique serial,uuid,asset_tag,mac_address,permanent_mac_address,wwid \
    -addresses 10.0.0.0/8 -at 2026-12-03T00:00:00Z
```

A later day of the same hosts is the same run with another `-at` and
`-out`: the same names and seed give the same hosts.

Hosts that differ, in their OS release, their packages or their hardware,
are written by one run per group of hosts, each from its own template and
its own names. A group whose facts change between days is
written from a template edited to match.

- `-template DIR` (required): every `*.jsonl` in DIR becomes a file of every
  fake host, under the same name.
- `-out DIR` (required): one directory per host, named after it. DIR must
  not exist, so that a run never mixes with an earlier one.
- `-names FILE` (required): one host a line, by the name it reports and
  its directory under `-out`. Names are what people search and sort by, so
  give them the shape your hosts' names have.
- `-seed TEXT` (required): the machine IDs and the values of `-unique`
  derive from it and the host's name, so the same seed gives the same hosts
  on every run.
- `-unique KEYS`: comma-separated property names, at any depth of `data`,
  whose string values each host gets its own of. Every digit is replaced by
  a digit and every letter by a letter of the same case, so a MAC address
  stays a MAC address and a serial keeps its length. A value with a
  backslash escape keeps the template's.
- `-addresses NETWORKS`: comma-separated networks, such as
  `10.0.0.0/8,2001:db8::/32`. Every property value that is an address in
  one of them is counted up from the template's: the first host of `-names`
  keeps it, the second gets the next address, and so on, so the order of
  `-names` decides which host gets which address. The run stops when a
  host's address would leave the network. Give groups of hosts templates
  whose addresses are far enough apart. A fake host's address may be that
  of a real host on your network: list the fake hosts, and run nothing
  against them.
- `-at TIME` (required): `generated_at` of every record, in RFC 3339.

## What is rewritten

In every record, `host`, `machine_id` and `generated_at` are replaced, and
the values named by `-unique` and the addresses in `-addresses`; nothing is
added, and every other property
stays as the template wrote it.

## License

This project is licensed under the [MIT License](./LICENSE).
