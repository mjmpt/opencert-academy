---
id: pcap-l-1.3.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-1.3.1]
lang: en
title: "Managing external packages and project dependencies"
summary: "Creating a virtual environment, installing third-party packages with pip, recording exact versions in a requirements file and restoring them on another machine."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/venv.html
    title: "Virtual Environments and Packages (Python Tutorial)"
    checked: 2026-12-23
    expect: ["virtual environment"]
  - url: https://docs.python.org/3/installing/index.html
    title: "Installing Python Modules (Python Documentation)"
    checked: 2026-12-23
    expect: ["pip"]
  - url: https://docs.python.org/3/library/venv.html
    title: "venv (Python Standard Library)"
    checked: 2026-12-23
    expect: ["python -m venv"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report depends on different packages across machines

A developer writes a report tool that uses a third-party library. On her laptop it runs. On the build server it fails at the first line with `ModuleNotFoundError`, and on a colleague's machine it runs but prints a different number, because the library changed its default. The change request asks for a repeatable setup: one project environment, a list of the libraries the project needs, and exact versions that the server and the laptop both install. This lesson covers the tools the Python documentation gives for that job: `venv`, `pip`, and a requirements file.

## Virtual environments and requirements files

### Third-party packages and where they go

The standard library ships with Python. Projects can install additional third-party packages, for example from the Python Package Index. The standard installer for these packages is **pip**. The Python documentation recommends running pip as `python -m pip`, so that the pip that belongs to the active Python is the one that runs. This avoids the common mistake of installing a package into one Python and running the script with another.

By default, `pip install` writes packages into the site-packages folder of the Python installation. If two projects need different versions of the same library, they conflict. The fix is a **virtual environment**.

### Virtual environments

A virtual environment is a folder with its own Python launcher and its own site-packages folder. Use its Python executable to load packages installed in that environment. Shell activation is one way to select the executable. The standard library provides the `venv` module for creating one:

```text
python -m venv .venv
```

The command creates a folder named `.venv`. Activation differs by platform. On Linux and macOS the activation script is `.venv/bin/activate`. On Windows it is `.venv\Scripts\activate`. After activation, `python` and `pip` refer to the copies inside the environment. You can also skip activation and call `.venv/bin/python -m pip` directly, which is useful in scripts and automation.

### Installing and checking packages

Typical commands inside an active environment are:

- `python -m pip install requests` installs the newest version that fits the rules.
- `python -m pip install "requests==2.34.2"` pins one exact version.
- `python -m pip list` shows the packages and versions installed in the environment.
- `python -m pip show requests` shows details about one package, including its location.
- `python -m pip uninstall requests` removes a package.

The version specifiers used above follow the rules described in the packaging documentation. An exact pin uses `==`. Other operators, such as `>=` and `~=`, allow a range.

### Recording dependencies in a requirements file

A **requirements file** is a plain text file with one requirement per line. A project usually keeps it in its root folder with the name `requirements.txt`. The file is read by `pip install -r requirements.txt`, which installs every listed package. To record the exact versions currently installed, run `python -m pip freeze > requirements.txt`. The output reports installed distributions, including transitive dependencies, in requirements format. Some entries, such as direct URL installs, use syntax other than a version pin. Packaging bootstrap tools may be omitted by default.

The two approaches have different uses:

| Approach | What it records | Good for |
|---|---|---|
| Hand-written `requirements.txt` with ranges | the packages you chose | a short, stable list of direct dependencies |
| `pip freeze` output | installed distributions in requirements format | a repeatable build on another machine |

### Restoring the environment on another machine

To rebuild the environment, a team member creates a new virtual environment, activates it and runs `python -m pip install -r requirements.txt`. The result matches the recorded versions, which is the point of pinning. The environment folder itself is not copied between machines. It contains paths and binaries that belong to one computer, so the requirements file is the file that travels through version control.

## Record and restore a report's package versions

The team starts from an empty project folder called `report-tool`. The developer creates an environment, installs one library, and records the versions.

```text
cd report-tool
python -m venv .venv
source .venv/bin/activate
python -m pip install "requests==2.34.2"
python -m pip freeze > requirements.txt
```

The file `requirements.txt` now contains one line per installed package. The line for the package the team chose looks like this:

```text
requests==2.34.2
```

The other lines are the packages that `requests` depends on, each with its own pinned version. The script itself needs only `requests`, but `freeze` also records its dependencies, so the build server installs the same tree. Open the file after each `freeze` and read every line, because the list grows with each new package.

On the build server, the steps are repeated:

```text
cd report-tool
python -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m pip list
```

The `pip list` output should show `requests` at version `2.34.2`. If it shows a newer version, the server ran a different requirements file or an install without `-r`.

Finally, the script checks which installation it uses. This program reports the Requests version and checks whether the running interpreter is inside a virtual environment.

```python
# check_env.py
import sys
import requests

print(requests.__version__)   # 2.34.2
print(sys.prefix != sys.base_prefix)   # True inside a virtual environment
```

`sys.prefix` points to the environment folder, and `sys.base_prefix` points to the base installation. They differ only inside a virtual environment. This is a quick test that a script is running in the environment that the team intended.

## Verify the interpreter and its dependency metadata

The [Python Packaging User Guide example](https://packaging.python.org/en/latest/guides/installing-using-pip-and-virtual-environments/#install-a-package) installs Requests through an interpreter-specific pip invocation. The [pip check reference](https://pip.pypa.io/en/stable/cli/pip_check/) verifies that installed distributions have compatible dependencies. The adaptation below uses a scratch virtual environment and inspects metadata before handing a package list to the build server. It does not send an HTTP request with Requests.

```sh
python3 -m venv .venv
.venv/bin/python -m pip install "requests==2.34.2"
.venv/bin/python -m pip check
.venv/bin/python -m pip show requests
```

Expect `pip check` to print `No broken requirements found.` for a clean environment with this installation. The Requests metadata should show `Version: 2.34.2`, the training pin verified against its [release page](https://pypi.org/project/requests/2.34.2/). On systems without the Unix virtual environment layout, activate the environment using its platform-specific script or invoke its own Python executable directly.

The check answers whether the installed distributions' declared dependencies are compatible. Follow it with an application smoke test so the report's actual behavior is measured as well. If the check reports a missing dependency or mismatched version, capture its output and the interpreter path, then repair or recreate the scratch environment. A successful freeze is an inventory of installed distributions, and a successful check is evidence about their requirements. A fixed Python version, compatible platform, and access to the distributions are separate conditions for reproducing the install.

## Avoid installing into the wrong interpreter

- **Running `pip` for the wrong Python.** Use `python -m pip` so that the installer and the interpreter match. A bare `pip` may belong to another Python on the same machine.
- **Installing into the system Python.** Create a virtual environment for each project, so that projects do not change each other's packages.
- **Committing the `.venv` folder.** The folder holds machine-specific files. Commit `requirements.txt` instead, and add `.venv` to the ignore list.
- **Using `freeze` for a library.** The pinned list is for applications and builds. A library declares ranges in its project metadata, so that it works with many versions of its dependencies.
- **Forgetting to activate.** Without activation, `python -m pip install` still works, but the packages go into the environment you named, and a script run with the base Python cannot find them.

## Recognize dependency workflows for the exam

- Create a virtual environment with `python -m venv` and explain what the folder contains.
- Choose `python -m pip` over a bare `pip` for installing into a specific interpreter.
- Explain how a requirements file records and restores dependencies.
- Distinguish a hand-written requirements file from the output of `pip freeze`.
- Recognize that an environment folder is specific to one machine and is not the file to share.

## Confirm dependencies in the recreated environment

- A third-party package comes from the Python Package Index and is installed with pip.
- Use `python -m pip` so that the installer belongs to the interpreter that runs your code.
- A virtual environment separates the packages of one project from other projects.
- `pip freeze > requirements.txt` records exact versions, and `pip install -r requirements.txt` restores them.
- Share the requirements file, not the environment folder.
