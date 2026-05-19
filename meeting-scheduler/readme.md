Question was a variation of meeting scheduler. N rooms are given and streams of times will be given and 
we have to
schedule meeting. After storing the meeting we have to store audit logs for each room. We have to delete audit logs
after x days. Follow up questions were that rooms will have capactiy constraints so that we have to check if we can
organise meeting with given capacity. Also we have to minimise spillage of free time while sceduling meetings.
Spillage eg: if room1 is free from 9-10 am and room2 is free from 9am - 12pm and if a meeting comes for 9-10 am then we
should assign it to room1 as room1 will be booked for day . Concurrency handling was expected.

Requirements
    - Schedule meetings in N rooms
    - No conflicts
    - Store audit logs
    - Delete audit logs after x days
    - Algo to find available meeting room is to have minimum spillage

Domains
    - MeetingRoom
        - Id
        - Room Name
        - Capacity
    - Meetings
        - Id
        - startTime(convert to minutes)
        - duration
        - UserId
        - *MeetingRoom
    - MeetingTemporal
        - Id
        - *Meeting
    
Services
    - MeetingScheduler
        - ScheduleMeeting(userId int, startTime, duration string) *Meeting
            //1. Call FindVacantRoom
            //2. Add meeting to MeetingService
            //3. Add meeting to meeting temporal
    - MinimumSpillageService
        - FindVacantRoom(Map<Int, *MeetingRoom, Map<Int, *Meeting>) *MeetingRoom
    - MeetingRoomService
        - Map<Int, *MeetingRoom>
    - MeetingsService
        - Map<Int, *Meeting>
    - MeetingsTemporal
        - Map<Int, *MeetingTemporal>

Create database

Create table

Insert rows

Query rows

Database
    - id
    - name
    - tables map<id, *Table>
Schema
    - id
    - name
    - lastName
Table 
   - id
   - name
   - Schema *Schema

MysqlEngine
    map<id, *database>
map<id, *Table>
AddDatabase
AddTable
RemoveDatabase
RemoveTable


Database
    map<int, []*Schema> -> stores tableId to all rows
    
InsertRow(databaseName, tableName, schema)