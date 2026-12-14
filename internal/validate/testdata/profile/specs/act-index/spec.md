# act-index Specification

## Purpose

Keeps the index a faithful and harmless cache: work between rebuilds never makes a workspace invalid, and a change to acts that were already sealed always shows.

## Requirements

### Requirement: An index that is behind is not a breach
A validator SHALL NOT report a breach because the index or a segment is missing, because the root does not list a segment that is there, or because the root's entries differ from the acts of the open months. It SHOULD warn. A sealed month that holds acts and has no segment SHALL be treated in the same way, whenever the acts were added.

#### Scenario: An act has just been written
- **WHEN** an act has been added to the current month and the index has not been rebuilt
- **THEN** a validator may warn, and the workspace is valid

#### Scenario: There is no index
- **WHEN** a workspace has acts and no `index.yaml`
- **THEN** a validator may warn, and the workspace is valid

#### Scenario: A late act is the first of its month
- **WHEN** a branch adds an October act in December to a workspace that had none from October and has no segment for it
- **THEN** a validator may warn that the index is out of date, and the workspace is valid

### Requirement: A segment that disagrees with its month is a breach
When a sealed month's number of files differs from its `count`, its files are not those its segment lists, or an entry of the segment differs from its act, a validator SHALL report a breach. It SHALL name the files the segment does not list and the ids it lists that have no file, or every file in the month when the segment is missing.

#### Scenario: A late merge adds an act
- **WHEN** a sealed month has a segment, and a merge adds an act to that month
- **THEN** a validator reports a breach that names the added file

#### Scenario: A sealed act is removed
- **WHEN** an act that a segment lists is removed
- **THEN** a validator reports a breach that names its id

### Requirement: A segment is written anew only when nothing it lists is lost
A rebuild SHALL NOT change a segment on its own. When it is asked to, it MAY write a segment anew with acts that were added late, provided that every act the segment lists is still there and is as its entry says. Otherwise it SHALL refuse, and the act is put back as it was.

#### Scenario: A late act is already shared
- **WHEN** a merge that added an act to a sealed month is already shared, and the person asks for its segment to be written anew
- **THEN** the new segment lists the old acts and the late one, the root's `count` matches, and the workspace is valid

#### Scenario: A listed act is gone
- **WHEN** a person asks for a segment to be written anew, and an act it lists has been removed
- **THEN** the rebuild refuses, and names the act

### Requirement: Only acts seal a month
A month SHALL be sealed once an act in the workspace was minted two or more months after it. A file that is not an act SHALL seal nothing. A segment for a month that is not sealed SHALL be a breach, and is put right by removing it and rebuilding.

#### Scenario: A malformed file has a later id
- **WHEN** the only file whose id was minted two months after the open month has no `standing`
- **THEN** the month is not sealed

#### Scenario: An open month has a segment
- **WHEN** there is a segment for the month in which the newest act was minted
- **THEN** a validator reports a breach that names the segment

### Requirement: An index file is complete
The root index SHALL have `format`, `segments` and `entries`, and a segment SHALL have `format` and `entries`, with a list that holds nothing written `[]`. An entry SHALL have exactly `id`, `skill`, `standing` and `timestamp`.

#### Scenario: No month is sealed
- **WHEN** a workspace has no sealed month, and its root index has no `segments`
- **THEN** a validator reports a breach, and `segments: []` is accepted
