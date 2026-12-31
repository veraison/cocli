# Corim Command Line Interface

In this document we describe how to use Corim Command Line Interface tool `cocli` 

* [Installation](#installing-and-configuring)
* [Command Snapshot](#cocli-command-snapshot)
* [Supported Commands](#supported-commands)
  * [CoMID Commands](#comids-manipulation)
    * [Create](#create)
    * [Display](#display)
  * [CoTS Commands](#cotss-manipulation)
    * [Create](#create-1)
    * [Display](#display-1)
  * [CoTL Commands](#cotls-manipulation)
    * [Create](#create-2)
    * [Display](#display-2)
    * [Validate](#validate)
  * [CoEV / SPDM-TOC Commands](#coevs-manipulation)
    * [Create](#create-3)
    * [Display](#display-3)
  * [CoRIM Commands](#corims-manipulation)
    * [Create](#create-4)
    * [Sign](#sign)
    * [Verify](#verify)
    * [Display](#display-4)
    * [Extract](#extract-coswids-comids-cotss-and-cotls)
  * [CoRIM Submission](#corim-submission-to-veraison)
    * [Remote Authentication](#remote-service-authentication)
  * [Command Synopsis](#visual-synopsis-of-the-available-commands)

# Installing and configuring

To install the `cocli` command, do:
```
$ go install github.com/veraison/cocli@latest
```

> **NOTE:** to install a version of `cocli` that understands the old CoRIM wire format (up to draft-ietf-rats-corim-06), use the following: 
> ```
> $ go install github.com/veraison/cocli@v0.0.1-compat
> ```
> This is required in order to parse the CoRIM manifests that are currently being issued by NVIDIA and Solidigm.


To configure auto-completion, use the `completion` subcommand. For example, if `bash` is your shell, you would do something like:
```
$ cocli completion bash > ~/.bash_completion.d/cocli
$ . ~/.bash_completion
```

If you are using Git Bash or a similar environment, you would do something like:
```
$ mkdir -p ~/.local/share/bash-completion/completions
$ cocli completion bash > ~/.local/share/bash-completion/completions/cocli
$ source ~/.local/share/bash-completion/completions/cocli
```
to get automatic command completion and suggestions using the TAB key.

To get a list of the supported shells, do:
```
$ cocli completion --help
```
# Cocli Command Snapshot
This document provides step-by-step instructions for how to use the `cocli` tool to manipulate CoRIMs, CoMIDs, CoTS and CoTLs.

```mermaid 
flowchart TD
  subgraph COCLI["<b>COCLI COMMANDS</b>"]
    style COCLI fill:#ffffff, stroke:#333,stroke-width:4px
    subgraph CORIMCMD["<b>CORIM COMMANDS</b> \n
        cocli corim create \n cocli corim display \n cocli corim sign \n cocli corim verify\n cocli corim extract\n cocli corim submit"]
    end
    subgraph COMIDCMD["<b>COMID COMMANDS</b> \n cocli comid create \n cocli comid display"]
    end

    subgraph COTSCMD["<b>COTS COMMANDS</b> \n cocli cots create \n cocli cots display"]
    end
    subgraph COTLCMD["<b>COTL COMMANDS</b> \n cocli cotl create \n cocli cotl display \n cocli cotl validate"]
    end
    subgraph COEVCMD["<b>COEV / SPDM-TOC COMMANDS</b> \n cocli coev create \n cocli coev display \n cocli spdm-toc create \n cocli spdm-toc display"]
    end
  end
 CORIM ---> CORIMCMD
subgraph CORIM["<b>CoRIM</b>"]
      subgraph CoMID["COMIDs\n"]
        CM3["CoMID-N"]
        CM2["CoMID-2"]
        CM1["CoMID-1"]
        CM1  -.- CM2
        CM2  -.- CM3
        CM3 ---> COMIDCMD
     end
     
    subgraph CoSWID["CoSWID\n"]
        CSW1["CoSWID-1"]
        CSW2["CoSWID-2"]
        CSW3["CoSWID-N"]
        CSW1  -.- CSW2
        CSW2 -.- CSW3
    end

    subgraph CoTS["COTS\n"]
        CS3["CoTS-N"]
        CS2["CoTS-2"]
        CS1["CoTS-1"]
        CS1  -.- CS2
        CS2  -.- CS3
        CS3 ---> COTSCMD
    end

    subgraph CoTL["COTL\n"]
        CL3["CoTL-N"]
        CL2["CoTL-2"]
        CL1["CoTL-1"]
        CL1  -.- CL2
        CL2  -.- CL3
        CL3 ---> COTLCMD
    end

end
 
```

# Supported Commands
This section describes all the available commands supported by `cocli` tool

## CoMIDs manipulation

The `comid` subcommand allows you to create, display and validate CoMIDs.

### Create

Use the `comid create` subcommand to create a CBOR-encoded CoMID, passing its
JSON representation via the `--template` switch (or equivalently its `-t` shorthand):

* Please inspect `comid` JSON templates as examples under `data/comid/templates` `comid-*.json`

```
$ cocli comid create --template data/comid/templates/comid-dice-refval.json
```
On success, you should see something like the following printed to stdout:
```
>> created "comid-dice-refval.cbor" from "comid-dice-refval.json"
```

The CBOR-encoded CoMID file is stored in the current working directory with a
name derived from its template.  If you want, you can specify a different
target directory using the `--output-dir` command line switch (abbrev. `-o`)
```
$ cocli comid create --template data/comid/templates/comid-dice-refval.json --output-dir /tmp
>> created "/tmp/comid-dice-refval.cbor" from "comid-dice-refval.json"
```
Note that the output directory, as well as all its parent directories, MUST
pre-exist.

You can also create multiple CoMIDs in one go.  Suppose all your templates are
stored in the `templates/` folder:
```
$ tree templates/
templates/
├── comid-dice-refval1.json
├── comid-dice-refval2.json
...
└── comid-dice-refvaln.json
```
Then, you can use the `--template-dir` (abbrev. `-T`), and let the tool load,
validate, and CBOR-encode the templates one by one:
```
$ cocli comid create --template-dir templates
>> created "comid-dice-refval1.cbor" from "templates/comid-dice-refval1.json"
>> created "comid-dice-refval2.cbor" from "templates/comid-dice-refval2.json"
...
>> created "comid-dice-refvaln.cbor" from "templates/comid-dice-refvaln.json"
```

You can specify both the `-T` and `-t` switches as many times as needed, and
even combine them in one invocation:
```
$ cocli comid create -T comid-templates/ \
                   -T comid-templates-aux/ \
                   -t extra-comid.json \
                   -t yet-another-comid.json \
                   -o /var/spool/comid
```

**NOTE** that since the output file name is deterministically generated from the
template file name, all the template files (when from different directories)
MUST have different base names.

For profile-specific CoMIDs (e.g., CCA platform or CCA realm), pass the profile
URI using the `--profile` (abbrev. `-p`) switch:
```
$ cocli comid create \
    --template data/comid/templates/comid-cca-refval.json \
    --profile "tag:arm.com,2025:cca_platform#1.0.0"
>> created "comid-cca-refval.cbor" from "comid-cca-refval.json"
```
```
$ cocli comid create \
    --template data/comid/templates/comid-cca-realm-refval.json \
    --profile "tag:arm.com,2025:cca_realm#1.0.0"
>> created "comid-cca-realm-refval.cbor" from "comid-cca-realm-refval.json"
```
The supplied profile URI is applied to all templates in that invocation.


### Display

Use the `comid display` subcommand to print to stdout one or more CBOR-encoded
CoMIDs in human readable (JSON) format.

You can supply individual files using the `--file` switch (abbrev. `-f`), or
directories that may (or may not) contain CoMID files using the `--dir` switch
(abbrev. `-d`).  Only valid CoMIDs will be displayed, and any decoding or
validation error will be printed alongside the corresponding file name.

For example:
```
$ cocli comid display --file data/comid/comid-dice-refval.cbor
```
provided the `comid-dice-refval.cbor` file contains valid CoMID, would print something like:
```
>> [comid-dice-refval.cbor]
{
  "tag-identity": {
    "id": "1d5a8c7c-1c70-4c56-937e-3c5713ae5a83"
  },
  "triples": {}
[...]
}
```
While a `data/comid/` folder with the following contents:
```
$ tree data/comid/
data/comid/
├── rubbish.cbor
├── 1.cbor
└── 2.cbor
```
could be inspected in one go using:
```
$ cocli comid display --dir data/comid/
```
which would output something like:
```
>> failed displaying "comids.d/rubbish.cbor": CBOR decoding failed: EOF
>> [data/comid/1.cbor]
{
  "tag-identity": {
    "id": "43bbe37f-2e61-4b33-aed3-53cff1428b16"
  },
[...]
}
>> [data/comid/2.cbor]
{
  "tag-identity": {
    "id": "366d0a0a-5988-45ed-8488-2f2a544f6242"
  },
[...]
}
Error: 1/3 display(s) failed
```

One or more files and directories can be supplied in the same invocation, e.g.:
```
$ cocli comid display -f m1.cbor \
                    -f comids.d/m2.cbor \
                    -d /var/spool/comids \
                    -d yet-another-comid-folder/
```

## CoTSs manipulation
The `cots` subcommand allows you to create, display and validate CoTSs.

### Create

Use the `cots create` subcommand to create a CBOR-encoded CoTS. The `environment` switch takes in a JSON template specifiying the environments that are valid for the keys specified and the `tas` switch takes in a directory of trust anchors files:

* Please inspect `data/cots/templates` JSON templates as examples for `environment` and `claims`


```
$ cocli cots create --environment data/cots/templates/env/vendor.json --tafile data/cots/shared_ta.ta
```
On success, you should see something like the following printed to stdout:
```
>> created "vendor.cbor"
```

The CBOR-encoded CoTS file is stored in the current working directory with a
name derived from its environment template.  If you want, you can specify a different
target directory and file name using the `--output` command line switch (abbrev. `-o`)
```
$ cocli cots create --environment data/cots/templates/env/vendor.json --tafile data/cots/shared_ta.ta --output /tmp/myCots.cbor
>> created "/tmp/myCots.cbor"
```
Note that the output directory, as well as all its parent directories, MUST pre-exist.

### Display

Use the `cots display` subcommand to print to stdout one or more CBOR-encoded
CoTSs in human readable (JSON) format.

You can supply individual files using the `--file` switch (abbrev. `-f`), or
directories that may (or may not) contain CoTS files using the `--dir` switch
(abbrev. `-d`).  Only valid CoTSs will be displayed, and any decoding or
validation error will be printed alongside the corresponding file name.

For example:
```
$ cocli cots display --file vendor.cbor
```
provided the `vendor.cbor` file contains valid CoTS, would print something like:
```
>> [vendor.cbor]
{
  "environments": [
    {
      "environment": {
        "class": {
          "vendor": "Zesty Hands, Inc."
        }
      }
    }
  ],
  "keys": {
    "tas": [
      {
        "format": 1,
        "data": "ooICejCCAnYwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAATjUaoQOSQHpL0DfKC8EVTQ5wHwZ085yyxPkhBpLOu+7B0nl33FYWV1Hg4je/37FTbpmohFkUKWYd81z8C/K1DMBBQBXEXJrLBGKnFd1xCgeMAVSfEBPzCCAgEwPjELMAkGA1UEBgwCVVMxEDAOBgNVBAoMB0V4YW1wbGUxHTAbBgNVBAMMFEV4YW1wbGUgVHJ1c3QgQW5jaG9yoIIBvTCCAWSgAwIBAgIVANCdkL89UlzHc9Ui7XfVniK7pFuIMAoGCCqGSM49BAMCMD4xCzAJBgNVBAYMAlVTMRAwDgYDVQQKDAdFeGFtcGxlMR0wGwYDVQQDDBRFeGFtcGxlIFRydXN0IEFuY2hvcjAeFw0yMjA1MTkxNTEzMDdaFw0zMjA1MTYxNTEzMDdaMD4xCzAJBgNVBAYMAlVTMRAwDgYDVQQKDAdFeGFtcGxlMR0wGwYDVQQDDBRFeGFtcGxlIFRydXN0IEFuY2hvcjBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABONRqhA5JAekvQN8oLwRVNDnAfBnTznLLE+SEGks677sHSeXfcVhZXUeDiN7/fsVNumaiEWRQpZh3zXPwL8rUMyjPzA9MB0GA1UdDgQWBBQBXEXJrLBGKnFd1xCgeMAVSfEBPzALBgNVHQ8EBAMCAoQwDwYDVR0TAQH/BAUwAwEB/zAKBggqhkjOPQQDAgNHADBEAiALBidABsfpzG0lTL9Eh9b6AUbqnzF+koEZbgvppvvt9QIgVoE+bhEN0j6wSPzePjLrEdD+PEgyjHJ5rbA11SPq/1M="
      }
    ]
  }
}

```
While a `data/cots` folder with the following contents:
```
$ tree cots/
cots/
├── rubbish.cbor
├── namedtastore.cbor
├── vendor.cbor
```
could be inspected in one go using:
```
$ cocli cots display --dir data/cots/
```
which would output something like:
```
>> [data/cots/namedtastore.cbor]
{
  "environments": [
    {
      "namedtastore": "Miscellaneous TA Store"
    }
  ],
  "keys": {
    "tas": [
      {
        "format": 1,
        "data": "ooIC1TCCAtEwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAATN0f5kzywEzZOYbaV23O3N8cku39JoLNjlHPwECbXDDWp0LpAO1z248/hoy6UW/TZMTPPR/93XwHsG16mSFy8XBBSKhM/5gJWjvDbW7qUY1peNm9cfYDCCAlwwXDELMAkGA1UEBgwCVVMxHzAdBgNVBAoMFlNub2JiaXNoIEFwcGFyZWwsIEluYy4xLDAqBgNVBAMMI1Nub2JiaXNoIEFwcGFyZWwsIEluYy4gVHJ1c3QgQW5jaG9yoIIB+jCCAZ+gAwIBAgIUEBuTRGXAEEVEHhu4xafAnqm+qYgwCgYIKoZIzj0EAwIwXDELMAkGA1UEBgwCVVMxHzAdBgNVBAoMFlNub2JiaXNoIEFwcGFyZWwsIEluYy4xLDAqBgNVBAMMI1Nub2JiaXNoIEFwcGFyZWwsIEluYy4gVHJ1c3QgQW5jaG9yMB4XDTIyMDUxOTE1MTMwOFoXDTMyMDUxNjE1MTMwOFowXDELMAkGA1UEBgwCVVMxHzAdBgNVBAoMFlNub2JiaXNoIEFwcGFyZWwsIEluYy4xLDAqBgNVBAMMI1Nub2JiaXNoIEFwcGFyZWwsIEluYy4gVHJ1c3QgQW5jaG9yMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEzdH+ZM8sBM2TmG2ldtztzfHJLt/SaCzY5Rz8BAm1ww1qdC6QDtc9uPP4aMulFv02TEzz0f/d18B7BtepkhcvF6M/MD0wHQYDVR0OBBYEFIqEz/mAlaO8NtbupRjWl42b1x9gMAsGA1UdDwQEAwIChDAPBgNVHRMBAf8EBTADAQH/MAoGCCqGSM49BAMCA0kAMEYCIQC2cf43f3PPlCO6/dxv40ftIgxxToKHF72UzENv7+y4ygIhAIGtC/r6SGaFMaP7zD2EloBuIXTtyWu8Hwl+YGdXRY93"
      }
    ]
  }
}
>> failed displaying "data/cots/rubbish.cbor": CBOR decoding failed: cbor: cannot unmarshal primitives into Go value of type cots.ConciseTaStore
>> [data/cots/vendor.cbor]
{
  "environments": [
    {
      "environment": {
        "class": {
          "vendor": "Zesty Hands, Inc."
        }
      }
    }
  ],
  "keys": {
    "tas": [
      {
        "format": 1,
        "data": "ooICejCCAnYwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAATjUaoQOSQHpL0DfKC8EVTQ5wHwZ085yyxPkhBpLOu+7B0nl33FYWV1Hg4je/37FTbpmohFkUKWYd81z8C/K1DMBBQBXEXJrLBGKnFd1xCgeMAVSfEBPzCCAgEwPjELMAkGA1UEBgwCVVMxEDAOBgNVBAoMB0V4YW1wbGUxHTAbBgNVBAMMFEV4YW1wbGUgVHJ1c3QgQW5jaG9yoIIBvTCCAWSgAwIBAgIVANCdkL89UlzHc9Ui7XfVniK7pFuIMAoGCCqGSM49BAMCMD4xCzAJBgNVBAYMAlVTMRAwDgYDVQQKDAdFeGFtcGxlMR0wGwYDVQQDDBRFeGFtcGxlIFRydXN0IEFuY2hvcjAeFw0yMjA1MTkxNTEzMDdaFw0zMjA1MTYxNTEzMDdaMD4xCzAJBgNVBAYMAlVTMRAwDgYDVQQKDAdFeGFtcGxlMR0wGwYDVQQDDBRFeGFtcGxlIFRydXN0IEFuY2hvcjBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABONRqhA5JAekvQN8oLwRVNDnAfBnTznLLE+SEGks677sHSeXfcVhZXUeDiN7/fsVNumaiEWRQpZh3zXPwL8rUMyjPzA9MB0GA1UdDgQWBBQBXEXJrLBGKnFd1xCgeMAVSfEBPzALBgNVHQ8EBAMCAoQwDwYDVR0TAQH/BAUwAwEB/zAKBggqhkjOPQQDAgNHADBEAiALBidABsfpzG0lTL9Eh9b6AUbqnzF+koEZbgvppvvt9QIgVoE+bhEN0j6wSPzePjLrEdD+PEgyjHJ5rbA11SPq/1M="
      }
    ]
  }
}

Note: One of more files and directories can be supplied in the same invocation, using -f and -d directive:

```

## CoTLs manipulation

The `cotl` subcommand allows you to create, display and validate Concise Tag
Lists (CoTLs). A CoTL activates the tags it lists for a given period of time.

### Create

Use the `cotl create` subcommand to create a CBOR-encoded CoTL. Unlike CoMIDs,
CoTLs are not created from a template. Instead, supply the tag ID of the CoTL
using the `--id` switch (abbrev. `-i`), one or more tags to activate using the
`--tag` switch (abbrev. `-t`), and the end of the validity period using the
`--not-after` switch:
```
$ cocli cotl create --id my-cotl \
  --tag 123e4567-e89b-12d3-a456-426614174000 \
  --tag component-fw \
  --not-after 2100-01-01T00:00:00Z
>> created "cotl.cbor"
```

Tag IDs can be UUIDs or text, and timestamps can be RFC 3339 or Unix seconds,
without fractions of a second.

Optionally, set the tag version of the CoTL using the `--tag-version` switch,
the start of the validity period using the `--not-before` switch, and the output
file using the `--output` switch (abbrev. `-o`). Use the `.cbor` extension for
the output file, because the other subcommands ignore files without it.

### Display

Use the `cotl display` subcommand to print to stdout one or more CBOR-encoded
CoTLs in human readable (JSON) format.

You can supply individual files using the `--file` switch (abbrev. `-f`), or
directories that may (or may not) contain CoTL files using the `--dir` switch
(abbrev. `-d`):
```
$ cocli cotl display --file cotl.cbor
>> [cotl.cbor]
{
  "tag-identity": {
    "tag-id": "my-cotl"
  },
  "tags-list": [
    {
      "tag-id": "123e4567-e89b-12d3-a456-426614174000"
    },
    {
      "tag-id": "component-fw"
    }
  ],
  "tl-validity": {
    "not-after": "2100-01-01T00:00:00Z"
  }
}
```

### Validate

Use the `cotl validate` subcommand to check that one or more CBOR-encoded CoTLs
are well-formed and have not expired. Files and directories are supplied in the
same way as for `cotl display`:
```
$ cocli cotl validate --file cotl.cbor
[valid] "cotl.cbor"
```

By default, the validity period is checked against the current time. Use the
`--now` switch to check against a different one:
```
$ cocli cotl validate --file cotl.cbor --now 2101-01-01T00:00:00Z
[invalid] "cotl.cbor": CoTL has expired (not-after is in the past)
Error: 1/1 validation(s) failed
```

A CoTL that is not valid yet, or that lists the same tag more than once, only
triggers a warning.

## CoEVs manipulation

Two subcommands are available, each handling a distinct payload type:

- `coev` — creates and displays `tagged-concise-evidence` payloads (CBOR
  tag 571): a single standalone Concise Evidence item.
- `spdm-toc` — creates and displays `tagged-spdm-toc` payloads (CBOR tag
  570): a collection of Concise Evidence items carrying SPDM indirect
  measurement references, represented in JSON as an object with a
  `"tagged-evidence"` key.

Each subcommand enforces its payload type: templates or files of the wrong type
are rejected with an error.

### Create

Use the `create` subcommand to create a CBOR-encoded payload from a JSON
template, passing the template via the `--template` switch (abbrev. `-t`).

* Please inspect the JSON templates under `data/coev/templates/ce/` and `data/coev/templates/toc/` as examples.

Create a tagged-concise-evidence payload (CBOR tag 571):

```
$ cocli coev create --template data/coev/templates/ce/example-concise-evidence.json
>> created "example-concise-evidence.cbor" from "data/coev/templates/ce/example-concise-evidence.json"
```

Create a tagged-spdm-toc payload (CBOR tag 570):

```
$ cocli spdm-toc create --template data/coev/templates/toc/example-spdm-toc.json
>> created "example-spdm-toc.cbor" from "data/coev/templates/toc/example-spdm-toc.json"
```

The CBOR-encoded file is stored in the current working directory with a name
derived from the template.  Use `--output-dir` (abbrev. `-o`) to write to a
different directory:

```
$ cocli spdm-toc create --template data/coev/templates/toc/example-spdm-toc.json --output-dir /tmp
>> created "/tmp/example-spdm-toc.cbor" from "data/coev/templates/toc/example-spdm-toc.json"
```

Multiple templates can be processed in one go using `--template-dir` (abbrev.
`-T`), and the `-t` and `-T` switches can be freely combined:

```
$ cocli coev create --template-dir data/coev/templates/ce/ --output-dir /tmp
$ cocli spdm-toc create --template-dir data/coev/templates/toc/ --output-dir /tmp
```

### Display

Use the `display` subcommand to print one or more CBOR-encoded payloads in
human-readable (JSON) format.  Supply individual files with `--file` (abbrev.
`-f`) or scan a directory with `--dir` (abbrev. `-d`).

Display a tagged-spdm-toc file (CBOR tag 570):

```
$ cocli spdm-toc display --file data/coev/example-spdm-toc.cbor
>> [data/coev/example-spdm-toc.cbor]
{
  "tagged-evidence": [
    {
      "ev-triples": {
        "evidence-triples": [
          {
            "environment": { "class": { "id": { "type": "oid", "value": "1.3.6.1.4.1.5703..." } } },
            "measurements": [ { "key": { "type": "string", "value": "BRP" }, "value": { "spdm-indirect": { "index": [3] } } } ]
          },
[...]
        ]
      }
    }
  ]
}
```

Display a tagged-concise-evidence file (CBOR tag 571):

```
$ cocli coev display --file data/coev/example-concise-evidence.cbor
>> [data/coev/example-concise-evidence.cbor]
{
  "ev-triples": {
    "evidence-triples": [
[...]
    ]
  }
}
```

A directory can be scanned in one go (all files must be of the matching type):

```
$ cocli spdm-toc display --dir data/coev/
```

## CoSWID manipulation

Tooling to manipulate `CoSWID` is not currently available under Project Veraison.
However CoSWID can be part of CoRIM by constructing CoSWID CBOR by other indistry available
tools such as [swid-tools](https://github.com/usnistgov/swid-tools) and including them
as mentioned under [CORIM Construction](CORIM.md)

## CoRIMs manipulation

The `corim` subcommand allows you to create, display, sign, verify CoRIMs or submit
a CoRIM using the [Veraison provisioning API](https://github.com/veraison/docs/tree/main/api/endorsement-provisioning).
It also provides a means to extract as-is the embedded CoSWIDs, CoMIDs, CoTSs and CoTLs and save
them as separate files.

### Create

Use the `corim create` subcommand to create a CBOR-encoded, unsigned CoRIM, by
passing its JSON representation via the `--template` switch (or equivalently its `-t` shorthand)
together with the CBOR-encoded CoMIDs, CoSWIDs, CoTS and/or CoTLs to be embedded.

* Please inspect `corim` JSON templates as examples under `data/corim/templates` `corim-*.json`

```
$ cocli corim create --template data/corim/templates/corim-full.json --comid data/comid/comid-dice-refval.cbor --coswid data/coswid/1.cbor --cots data/cots/vendor.cbor
```
On success, you should see something like the following printed to stdout:
```
>> created "corim-full.cbor" from "corim-full.json"
```

The CBOR-encoded CoRIM file is stored in the current working directory with a
name derived from its template.  If you want, you can specify a different
file name using the `--output` command line switch (abbrev. `-o`):
```
$ cocli corim create -t data/corim/templates/corim-full.json -m data/comid/comid-dice-refval.cbor -s data/coswid/1.cbor -c data/cots/c1.cbor -o unsigned-corim.cbor
>> created "unsigned-corim.cbor" from "corim-full.json"
```

CoMIDs, CoSWIDs, CoTSs and CoTLs can be either supplied as individual files, using the
`--comid` (abbrev. `-m`), `--coswid` (abbrev. `-s`) and `--cots` (abbrev. `-c`) switches respectively, or
as "per-folder" blocks using the `--comid-dir` (abbrev. `-M`), `--coswid-dir` and `--cots-dir`
(abbrev. `-C`) switch.  CoTLs are supplied using the `--cotl` and `--cotl-dir` switches, which
have no abbreviation.  For example:
```
$ cocli corim create --template data/corim/templates/corim-full.json --comid-dir data/comid/cbor/
```

Creation will fail if *any* of the inputs is non conformant.  For example, if
`data/comid/cbor/` contains an invalid CoMID file `rubbish.cbor`, an attempt to create a
CoRIM:
```
$ cocli corim create -t data/corim/templates/corim-full.json -M data/comid/cbor/
```
will fail with:
```
Error: error loading CoMID from data/comid/cbor/rubbish.cbor: EOF
```

### Sign

Use the `corim sign` subcommand to cryptographically seal the unsigned CoRIM
supplied via the `--file` switch (abbrev. `-f`).  The signature is produced
using the key supplied via the `--key` switch (abbrev. `-k`), which is expected
to be in [JWK](https://www.rfc-editor.org/rfc/rfc7517) format.  On success, the
resulting COSE Sign1 payload is saved to file whose name can be controlled using
the `--output` switch (abbrev. `-o`).  A CoRIM Meta template in JSON format must 
also be provided using the `--meta` switch (abbrev.`-m`).

* Please inspect the `data/corim/templates` directory for `meta` JSON templates.

For example, with the default output file:
```
$ cocli corim sign --file corim.cbor --key ec-p256.jwk --meta meta.json
>> "corim.cbor" signed and saved to "signed-corim.cbor"
```
Or, the same but with a custom output file:
```
$ cocli corim sign --file data/corim/corim-full.cbor \
                 --key data/keys/ec-p256.jwk \
                 --meta data/corim/templates/meta-full.json \
                 --output /var/spool/signed-corim.cbor
>> "corim-full.cbor" signed and saved to "/var/spool/signed-corim.cbor"
```

### Verify

Use the `corim verify` subcommand to cryptographically verify the signed CoRIM
supplied via the `--file` switch (abbrev. `-f`).

Verification can use either a JWK public key (`--key`, abbrev. `-k`) or the X.509
certificate chain in the COSE `x5chain` header. `--key` cannot be combined with
`--trust-anchors`, `--crl`, `--revocation-mode`, or `--intermediate`.
If `--key` is used on a CoRIM that also carries an
`x5chain` header, PKIX verification is skipped (a warning is printed to stderr).

**Key-based verification:**
```
$ cocli corim verify --file data/corim/signed-corim.cbor --key data/keys/ec-p256.jwk
>> "signed-corim.cbor" verified
```

**x5chain-based verification** — PKIX path validation against trusted anchors.
The COSE `x5chain` header carries the signing certificate at `[0]` and optional
intermediates at `[1..]`; the trust anchor is supplied via `--trust-anchors`, not
embedded in the header. Produce a signed CoRIM with `corim sign` using `--cert`.
Optionally embed intermediate certificates with `sign --intermediates`, or
supply them later with `verify --intermediate` (see below). Embedded
intermediates must not include the trust anchor (see
[Sign](#sign)). The unit tests in `cmd/corimVerify_x5chain_test.go` build fixtures
from the Veraison test PKI in `github.com/veraison/corim/testdata`.

When `--trust-anchors` is supplied (paths to DER or PEM files; may be repeated;
a PEM file may bundle multiple certificates), only those anchors are trusted
(override; no merge with system roots). When omitted, the OS trust store is used
(**not recommended** for production CoRIM trust decisions; a warning is printed
to stderr). `--crl` likewise takes paths to DER or PEM CRL files (PEM may contain
multiple CRLs; repeatable).

Use `--intermediate` on the verify command to supplement an incomplete header
chain. It accepts repeatable DER certificate or PEM bundle paths. These
certificates are used only for path building and do not grant trust; the path
must still lead to a configured trust anchor.

Test certificates ship under `cmd/testcases/test-certs/` (for example
`rootCA.der`). Use a CoRIM that was signed with a matching leaf certificate and
chain, not the key-only fixtures under `data/corim/`.
```
$ cocli corim verify --file signed-x5chain.cbor --trust-anchors cmd/testcases/test-certs/rootCA.der
$ cocli corim verify --file signed-x5chain.cbor --trust-anchors cmd/testcases/test-certs/rootCA.der --crl issuer.crl
$ cocli corim verify --file signed-x5chain.cbor --trust-anchors cmd/testcases/test-certs/rootCA.der --crl issuer.crl --crl-policy permissive
$ cocli corim verify --file signed-x5chain.cbor --trust-anchors root.pem \
    --intermediate issuer.pem --crl issuer.crl --revocation-mode leaf-only
```

`--revocation-mode` selects `full-chain` (check every non-anchor certificate),
`leaf-only` (check only the signing certificate), or `disabled` (skip revocation checks).
Supplied CRL files must still be readable and parseable when checks are disabled;
a warning states that they are not used for revocation checks.
When omitted, the mode is `full-chain` if `--crl` is supplied and `disabled`
otherwise. Explicit `full-chain` and `leaf-only` require `--crl`.

When CRL checking is enabled, `--crl-policy` selects `strict` (every checked
certificate must have a valid matching issuer CRL) or `permissive` (skip missing
issuer CRLs; expired matching CRLs are still rejected). `--crl-policy` without
`--crl` is rejected.

Verification can fail either because the cryptographic processing fails or
because the signed payload or protected headers are themselves invalid.  For example:
```
$ cocli corim verify --file data/corim/signed-corim-bad-signature.cbor --key data/keys/ec-p256.jwk
```
will give
```
Error: error verifying signed-corim-bad-signature.cbor with key ec-p256.jwk: verification failed ecdsa.Verify
```

### Display

Use the `corim display` subcommand to print to stdout a CoRIM in human
readable (JSON) format.

You must supply the file you want to display using the `--file` switch (abbrev.
`-f`).  Only a valid CoRIM will be displayed, and any occurring decoding or
validation errors will be printed instead.

The output has two logical sections: one for Meta (only if the CoRIM is signed)
and one for the CoRIM:
```
$ cocli corim display --file data/corim/signed-corim.cbor
Meta:
{
  "signer": {
    "name": "ACME Ltd signing key",
    "uri": "https://acme.example/signing-key.pub"
  },
[...]
}
CoRIM:
{
  "corim-id": "5c57e8f4-46cd-421b-91c9-08cf93e13cfc",
  "tags": [
    "2QH...",
[...]
  ]
}
```

By default, the embedded CoMID, CoSWID, CoTS and CoTL tags are not expanded, and what you
will see is the base64 encoding of their CBOR serialisation.  If you want to
peek at the tags' content, supply the `--show-tags` (abbrev. `-v`) switch, which
will add a further Tags section with one entry per each expanded tag:
```
$ cocli corim display --file data/corim/signed-corim.cbor --show-tags
Meta:
{
[...]
}
CoRIM:
{
[...]
}
Tags:
>> [ 0 ]
{
  "tag-identity": {
    "id": "366d0a0a-5988-45ed-8488-2f2a544f6242"
  },
[...]
}
>> [ 1 ]
{
  "tag-identity": {
    "id": "43bbe37f-2e61-4b33-aed3-53cff1428b16"
  },
[...]
}
>> [ 2 ]
{
  "tag-id": "com.acme.rrd2013-ce-sp1-v4-1-5-0",
[...]
}
```

### Extract CoSWIDs, CoMIDs, CoTSs and CoTLs

Use the `corim extract` subcommand to extract the embedded CoMIDs, CoSWIDs, CoTSs and CoTLs
from a CoRIM.

You must supply a CoRIM file using the `--file` switch (abbrev. `-f`) and
an optional output folder (default is the current working directory) using the
`--output-dir` switch (abbrev. `-o`).  Make sure that the output directory as
well as any parent folder exists prior to issuing the command.

On success, the found CoMIDs, CoSWIDs, CoTSs and CoTLs are saved in CBOR format
(the latter as `<index>-cotl.cbor`):
```
$ cocli corim extract --file data/corim/signed-corim.cbor --output-dir output.d/
$ tree output.d/
output.d/
├── 000000-comid.cbor
├── 000001-comid.cbor
├── 000002-coswid.cbor
└── 000003-cots.cbor
```

## CoRIM Submission to Veraison

Use the `corim submit` subcommand to upload a CoRIM using the Veraison provisioning API.
The CoRIM file containing the CoRIM data in CBOR format is supplied via the
`--corim-file` switch (abbrev. `-f`). The server URL where to upload the CoRIM
payload is supplied via the `--api-server` switch (abbrev. `-s`).
Further, it is required to supply the media type of the content via the
`--media-type` switch (abbrev. `-m`)
```
$ cocli corim submit \
  --corim-file data/corim/unsigned-corim.cbor \
  --api-server "https://veraison.example/endorsement-provisioning/v1/submit" \
  --media-type "application/corim-unsigned+cbor; profile=tag:arm.com,2025:psa#1.0.0"

>> "unsigned-corim.cbor" submit ok
```

#### Remote Service Authentication

The above will work if the remote service does not authenticate
endorsement-provisioning API calls. If the service does authenticate, then
cocli must be configured appropriately. This can be done using a `config.yaml`
file located in the current working directory, or in the standard config
path (usually `~/.config/cocli/config.yaml` on XDG-compliant systems). Please
see `./data/config/example-config.yaml` file for details of the configuration
that needs to be provided.

#### Note on TLS

If the scheme in the API server URL is HTTPS, `cocli` will attempt to establish
a TLS connection to the server, validating the server certificate using system CA
certs. It is possible to disable server certificate validation with
`-i`/`--insecure` flag. Alternatively, if the CA cert for the server is
available but is not installed in the system, it may be specified using
`-E`/`--ca-cert` flag.

## Visual Synopsis of the Available Commands

```mermaid
graph LR
    OEM[(OEM/ODM \n DB)]
    JSONTmplCoMID[["JSON \n template \n (CoMID)"]]

    JSONTmplCoSWID[["JSON \n template \n (CoSWID)"]]
    style JSONTmplCoSWID fill:#71797E
    click JSONTmplCoSWID "https://github.com/veraison/corim/issues/81"

    JSONTmplCoRIM[["JSON \n template \n (CoRIM)"]]
    JSONTmplMeta[["JSON \n template \n (Meta)"]]
    key((key))

    %% Cots nodes
    environments[["Environments"]]
    tas(("Trust \n anchors"))
    cas(("CA \n certificates"))
    permClaims[["Permanant claims"]]
    exclClaims[["Excluded claims"]]

    cliComidCreate($ cocli comid create)
    cliComidDisplay($ cocli comid display)
    style cliComidCreate fill:#00758f
    style cliComidDisplay fill:#00758f

    cliCotsCreate($ cocli cots create)
    cliCotsDisplay($ cocli cots display)
    style cliCotsCreate fill:#00758f
    style cliCotsDisplay fill:#00758f

    cliCotlCreate($ cocli cotl create)
    cliCotlDisplay($ cocli cotl display)
    cliCotlValidate($ cocli cotl validate)
    style cliCotlCreate fill:#00758f
    style cliCotlDisplay fill:#00758f
    style cliCotlValidate fill:#00758f

    cliCoswidCreate($ cocli coswid create)
    cliCoswidDisplay($ cocli coswid display)
    style cliCoswidCreate fill:#71797E
    style cliCoswidDisplay fill:#71797E


    cliCorimCreate($ cocli corim create)
    cliCorimSign($ cocli corim sign)
    cliCorimVerify($ cocli corim verify)
    cliCorimExtract($ cocli corim extract)
    cliCorimDisplay($ cocli corim display)
    cliCorimSubmit($ cocli corim submit)
    style cliCorimCreate fill:#00758f
    style cliCorimSign fill:#00758f
    style cliCorimVerify fill:#00758f
    style cliCorimExtract fill:#00758f
    style cliCorimDisplay fill:#00758f
    style cliCorimSubmit fill:#00758f

    provisioningEndpoint{{Veraison \n Provisioning \n Service}}

    CBORComid1((CBOR <br /> CoMID))
    CBORSwid1((CBOR <br /> SWID))
    CBORCots1((CBOR <br /> CoTS))
    CBORCotl1((CBOR <br /> CoTL))

    CBORComid2((CBOR <br /> CoMID))
    CBORSwid2((CBOR <br /> SWID))
    CBORCots2((CBOR <br /> CoTS))
    CBORCotl2((CBOR <br /> CoTL))

    CBORCorim((CBOR CoRIM))
    CoseSign1((COSE Sign1 CoRIM))
    signBool((T/F))

    OEM --> JSONTmplCoMID
    OEM --> JSONTmplCoSWID

    %% Cots items provisioning
    OEM --> environments
    OEM --> tas
    OEM --> cas
    OEM --> permClaims
    OEM --> exclClaims

    OEM --> JSONTmplCoRIM
    OEM --> JSONTmplMeta
    OEM --> key

    %% Cots individual items
    environments --> cliCotsCreate
    tas --> cliCotsCreate
    cas --> cliCotsCreate
    permClaims --> cliCotsCreate
    exclClaims --> cliCotsCreate


    JSONTmplCoMID --> cliComidCreate
    JSONTmplCoSWID --> cliCoswidCreate
    JSONTmplCoRIM --> cliCorimCreate
    JSONTmplMeta --> cliCorimSign
    key --> cliCorimSign
    key --> cliCorimVerify

    cliComidCreate --> CBORComid1
    cliCotsCreate --> CBORCots1
    cliCotlCreate --> CBORCotl1
    cliCoswidCreate --> CBORSwid1

    cliCorimCreate --> CBORCorim
    cliCorimSign --> CoseSign1
    cliCorimVerify --> signBool
    cliCorimSubmit -- to--> provisioningEndpoint

    CBORComid1 --> cliComidDisplay
    CBORComid1 --> cliCorimCreate

    CBORCots1 --> cliCorimCreate
    CBORCots1  --> cliCotsDisplay

    CBORCotl1 --> cliCorimCreate
    CBORCotl1 --> cliCotlDisplay
    CBORCotl1 --> cliCotlValidate

    CBORSwid1 --> cliCoswidDisplay
    CBORSwid1 --> cliCorimCreate

    CBORCorim --> cliCorimSubmit
    CBORCorim --> cliCorimSign
    CBORCorim --> cliCorimExtract
    CBORCorim --> cliCorimDisplay
    CoseSign1 --> cliCorimExtract
    CoseSign1 --> cliCorimVerify
    CoseSign1 --> cliCorimDisplay

    cliCorimExtract --> CBORComid2
    cliCorimExtract --> CBORSwid2
    cliCorimExtract --> CBORCots2
    cliCorimExtract --> CBORCotl2
```
