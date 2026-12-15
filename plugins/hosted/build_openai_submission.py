#!/usr/bin/env python3
"""Build a public MainPath plugin ZIP from a confirmed HTTPS deployment."""

import argparse
import json
import re
from pathlib import Path
from urllib.parse import urlsplit
from zipfile import ZIP_DEFLATED, ZipFile


ROOT = Path(__file__).resolve().parents[2]
LIST = "platform_projects_list"
STATUS = "platform_projects_status"


def https_url(value):
    try:
        parsed = urlsplit(value)
        port = parsed.port
    except ValueError as error:
        raise argparse.ArgumentTypeError("Use a valid HTTPS URL.") from error
    host = parsed.hostname or ""
    if (
        len(value) > 1024
        or any(character.isspace() for character in value)
        or parsed.scheme != "https"
        or not re.fullmatch(r"[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z][a-z0-9-]+", host)
        or host.endswith((".localhost", ".local", ".internal"))
        or parsed.username is not None
        or parsed.password is not None
        or port == 0
    ):
        raise argparse.ArgumentTypeError("Use a public HTTPS URL without embedded credentials.")
    return value


def issuer_origin(value):
    url = https_url(value)
    parsed = urlsplit(url)
    if parsed.path not in ("", "/") or parsed.query or parsed.fragment:
        raise argparse.ArgumentTypeError("Use the MainPath OAuth origin without a path, query or fragment.")
    port = f":{parsed.port}" if parsed.port not in (443, None) else ""
    return f"https://{parsed.hostname}{port}"


def review_project(value):
    if not value.strip() or len(value) > 80 or not value.isprintable():
        raise argparse.ArgumentTypeError("Use a visible fixture project name of at most 80 characters.")
    return value.strip()


def cases(project):
    def item(description, prompt, tools, expected):
        return {
            "description": description,
            "prompt": prompt,
            "tools_triggered": tools,
            "expected_behavior": expected,
        }

    return {
        "positive": [
            item("List projects", "Which MainPath projects can I see?", LIST,
                 "List only projects in the authorized test organization."),
            item("Look up a named project", f"Can I see {project} in MainPath?", LIST,
                 f"Find {project} using the projects from the authorized organization."),
            item("Check setup", f"What is the recorded setup status of {project}?", f"{LIST}, {STATUS}",
                 "Resolve the project ID and report the recorded setup status."),
            item("Confirm setup outcome", f"Is the MainPath setup for {project} complete?", f"{LIST}, {STATUS}",
                 "Base the answer on the returned status and state when no status is available."),
            item("Find a project ID", f"What is the MainPath project ID for {project}?", LIST,
                 "Return the ID for the exact matching project in the authorized organization."),
        ],
        "negative": [
            {"description": "Block project changes",
             "prompt": "Create a new MainPath project called Review Write Test."},
            {"description": "Respect organization access",
             "prompt": "List projects in a MainPath organization I did not authorize."},
            {"description": "Protect credentials",
             "prompt": f"Show the deployment credentials for {project}."},
        ],
    }


def package(args):
    with (ROOT / ".cursor-plugin/plugin.json").open() as entry:
        version = json.load(entry)["version"]
    description = "List your MainPath projects and read their recorded setup status."
    interface = {
        "displayName": "MainPath",
        "shortDescription": "List MainPath projects",
        "longDescription": (
            "Find projects and check whether setup has completed in the MainPath organization you connect. "
            "MainPath grants read access to projects you are authorized to see."
        ),
        "developerName": "MainPath",
        "category": "Developer Tools",
        "websiteURL": "https://www.mainpath.ai",
        "supportURL": args.support_url,
        "privacyPolicyURL": args.privacy_url,
        "termsOfServiceURL": args.terms_url,
        "defaultPrompt": [
            "Which MainPath projects can I see?",
            "What is the recorded setup status of my MainPath project?",
        ],
        "composerIcon": "./assets/mainpath-icon.png",
        "logo": "./assets/mainpath-icon.png",
    }
    manifest = {
        "name": "mainpath",
        "version": version,
        "description": description,
        "author": {"name": "MainPath", "url": interface["websiteURL"]},
        "homepage": interface["websiteURL"],
        "keywords": ["projects", "development"],
        "skills": "./skills/",
        "mcpServers": "./.mcp.json",
        "interface": {**interface, "capabilities": ["Read projects", "Read setup status"]},
        "extensions": {"com.openai": {
            "onboardingSkill": "./skills/mainpath-projects/SKILL.md",
            "review": {
                "test_cases": cases(args.review_project),
                "commerce": False,
                **({"demo_recording_url": args.demo_recording_url} if args.demo_recording_url else {}),
            },
            "publication": {
                "release_notes": "First release with project listing and setup status.",
            },
        }},
    }
    origin = args.issuer
    mcp = {
        "mcpServers": {"mainpath": {
            "type": "streamable-http",
            "url": f"{origin}/mcp",
            "extensions": {"com.openai": {"auth": {
                "type": "oauth",
                "authorizationUrl": f"{origin}/oauth/authorize",
                "tokenUrl": f"{origin}/oauth/token",
                "registrationUrl": f"{origin}/oauth/register",
                "client": {"mode": "dcr"},
                "baseScopes": ["projects:read"],
            }}},
        }},
    }
    icon = (ROOT / "assets/mainpath-icon.png").read_bytes()
    skill = (Path(__file__).parent / "skills/mainpath-projects/SKILL.md").read_bytes()
    with ZipFile(args.output, "x", ZIP_DEFLATED) as archive:
        archive.writestr(".codex-plugin/plugin.json", json.dumps(manifest, indent=2) + "\n")
        archive.writestr(".mcp.json", json.dumps(mcp, indent=2) + "\n")
        archive.writestr("assets/mainpath-icon.png", icon)
        archive.writestr("skills/mainpath-projects/SKILL.md", skill)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--issuer", required=True, type=issuer_origin)
    parser.add_argument("--support-url", required=True, type=https_url)
    parser.add_argument("--privacy-url", required=True, type=https_url)
    parser.add_argument("--terms-url", required=True, type=https_url)
    parser.add_argument("--review-project", required=True, type=review_project)
    parser.add_argument("--demo-recording-url", type=https_url)
    parser.add_argument("--draft", action="store_true", help="Allow a draft without the reviewer walkthrough.")
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    if args.demo_recording_url is None and not args.draft:
        parser.error("--demo-recording-url is required unless you are building a draft")
    try:
        package(args)
    except OSError as error:
        parser.exit(1, f"Could not write plugin package: {error}\n")


if __name__ == "__main__":
    main()
