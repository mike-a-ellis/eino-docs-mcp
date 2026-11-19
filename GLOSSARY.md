# Eino Docs MCP

A searchable index of public Eino documentation, served to AI agents over MCP.

## Language

**Index**:
The searchable collection of documents and chunks built from every source.

**Source**:
One configured feed of markdown files into the index, identified by a short name. Each source comes from one repository.
_Avoid_: Repository (an attribute of a source, not a synonym), feed, origin

**Official docs**:
The source named `docs`: the Eino user manual published on cloudwego.io. Frozen since 2026-05-25.
_Avoid_: Eino docs, user manual, website docs

**Component READMEs**:
The source named `eino-ext`: the per-component usage READMEs in the eino-ext repository.
_Avoid_: Ext docs, extension docs

**Document**:
One markdown file from a source, stored whole and addressed by its path.
_Avoid_: Page, file

**Chunk**:
One section of a document, split at H1/H2 boundaries, that search matches against.
_Avoid_: Section, fragment

**Path**:
The identifier of a document within the index. Paths from the component READMEs start with the source name; paths from the official docs carry no prefix.

**Sync**:
A full rebuild of the index from every source.
_Avoid_: Reindex, refresh

**Source updated date**:
The date of the latest upstream commit to a source, as of the last sync. For the component READMEs this is the latest commit to the whole eino-ext repository, not only to its READMEs.
_Avoid_: Last modified, updated at (which means sync time)
