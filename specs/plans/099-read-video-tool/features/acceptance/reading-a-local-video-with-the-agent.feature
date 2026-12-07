Feature: Reading a local video with the agent

  # Acceptance only (round 099, issue #212). Business language only.
  #
  # The operator runs models that can watch video and wants to discuss a video
  # file already on disk, the way tellme already lets the agent look at a
  # picture. The journey is about the agent showing the video to a model that
  # can watch it — on either kind of provider — and about telling the truth
  # when the file is not a video tellme can send, or the model was never said
  # to watch video at all.

  Rule: The agent can show a local video to a model that can watch

    Example: The operator asks about an MP4 clip and the model answers
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" that is a small MP4 video
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "a ball bouncing"
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      And the model asks to read the video file "clip.mp4"
      Then the request carried the video file "clip.mp4"
      And the video was attached as a "video/mp4" video
      And tellme prints the provider's answer "a ball bouncing"
      And tellme exits successfully

    Example: A WebM recording is attached as WebM
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "talk.webm" that is a small WebM video
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "a person speaking"
      When the operator starts tellme with the prompt "Summarise talk.webm"
      And the model asks to read the video file "talk.webm"
      Then the request carried the video file "talk.webm"
      And the video was attached as a "video/webm" video
      And tellme exits successfully

    Example: The video's kind is taken from its content, not its name
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "recording.bin" that is a small MP4 video
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "a street at night"
      When the operator starts tellme with the prompt "What is in recording.bin?"
      And the model asks to read the video file "recording.bin"
      Then the request carried the video file "recording.bin"
      And the video was attached as a "video/mp4" video
      And tellme exits successfully

  Rule: The same video reaches a Gemini model that can watch

    Example: The operator asks a Gemini model about an MP4 clip
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" that is a small MP4 video
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "a ball bouncing"
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      And the model asks to read the video file "clip.mp4"
      Then the request carried the video file "clip.mp4"
      And the video was attached as a "video/mp4" video
      And tellme prints the provider's answer "a ball bouncing"
      And tellme exits successfully

  Rule: The read-video tool is offered only when the selected model is declared to watch video, independently of seeing pictures

    Example: A model declared for neither pictures nor video is offered neither tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "plain" that can take neither images nor videos and whose endpoint records the request then answers "text only"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered no read-video tool
      And the request offered no read-image tool
      And tellme exits successfully

    Example: A model declared for video only is offered the video tool but not the picture tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And the request offered no read-image tool
      And tellme exits successfully

    Example: A model declared for both is offered both tools
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "both" that can take images and videos and whose endpoint records the request then answers "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And the request offered the read-image tool
      And tellme exits successfully

    Example: The tool-usage report always lists the read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      When the operator asks tellme for the tool-usage report
      Then the report lists the read-video tool
      And tellme exits successfully

  Rule: A video that cannot be sent fails loudly, never silently

    Example: A video past the size limit is refused before it is sent
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "long.mp4" that is larger than the video size limit
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What happens in long.mp4?"
      And the model asks to read the video file "long.mp4"
      Then the tool result reported the video is too large
      And the request carried no video
      And tellme exits successfully

    # [need clarification] The Gemini size limit is taken to be the same one pictures already use (14 MiB, decision D4). Whether Gemini's service holds video to that same bound is a fact to check against its live specification in technical research — not an operator decision — so it is not sent to /axb-clarify; this Example's outcome stands unless that check finds a lower bound.
    Example: A Gemini model has its own, smaller limit
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "medium.mp4" that is larger than the Gemini size limit but within the other provider's limit
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What happens in medium.mp4?"
      And the model asks to read the video file "medium.mp4"
      Then the tool result reported the video is too large
      And the request carried no video
      And tellme exits successfully

    Scenario Outline: A file that is not a supported video is refused, whatever it is called
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a file "<file>" whose content is <content>
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What is in <file>?"
      And the model asks to read the video file "<file>"
      Then the tool result reported the content is not a supported video
      And the request carried no video
      And tellme exits successfully

      Examples:
        | file        | content                         |
        | shot.mp4    | a PNG picture                   |
        | notes.webm  | plain text                      |
        | movie.webm  | a Matroska video                |
        | old.mp4     | an AVI video                    |
        | photo.mp4   | a HEIC picture                  |
        | song.mp4    | sound only, in the MP4 family   |

  Rule: Pictures and videos read in the same step travel together, and turns without video are untouched

    Example: The model reads a picture and a video in one step
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds an image file "frame.png" that is a small PNG picture
      And the workspace holds a video file "clip.mp4" that is a small MP4 video
      And a configured provider "both" that can take images and videos and whose endpoint records the request then answers "the frame is from the clip"
      When the operator starts tellme with the prompt "Is frame.png taken from clip.mp4?"
      And the model asks, in one step, to read the image file "frame.png" and then the video file "clip.mp4"
      Then the request carried the picture "frame.png" and then the video "clip.mp4", in that order, together after the step's tool results
      And tellme prints the provider's answer "the frame is from the clip"
      And tellme exits successfully

    Example: A turn with no video is untouched
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "plain answer"
      When the operator starts tellme with the prompt "Say hello"
      Then the request carried no video
      And tellme prints the provider's answer "plain answer"
      And tellme exits successfully

  Rule: A model wrongly declared to watch video fails the way any provider failure does today

    Example: The endpoint rejects the video and tellme reports the provider failure unchanged
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" that is a small MP4 video
      And a configured provider "screen" that can take videos and whose endpoint rejects any request carrying a video
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      And the model asks to read the video file "clip.mp4"
      Then tellme reports the provider failure exactly as it does for any rejected request
      And tellme adds no hint about the video setting
      And tellme exits with the provider-failure exit code

  Rule: The protection is part of every delivery

    # Documented narrowing (the round-059/062 precedent): whether a real
    # video-reading model accepts the file cannot be asked through the built
    # binary alone. The carriers are the Examples above — the fake endpoints
    # record the bytes that reached the request, the offered tools, and the
    # loud refusals — plus hermetic unit pins designed to fail if the video
    # serialization is removed or the picture/video labels are swapped.
    #
    # Not expressed here, by design (unit pins at the implementation layer;
    # spec FR-012, NFR-002, NFR-004, EC-001, EC-004, EC-006):
    #   - the pre-flight payload estimate counts a video by its size, exactly as
    #     a picture (clarify Q1 — the line's wording is unchanged);
    #   - picture-only and text-only requests are byte-for-byte what they were;
    #   - a video is never saved into the session history;
    #   - the size limit is inclusive at the boundary, on both providers;
    #   - an empty or unreadable file, and a stale request for the tool after
    #     the provider stopped declaring video.
    #
    # The clarify rounds closed every operator decision (D1–D4 on the issue;
    # Q1 → estimate unchanged, Q2 → WebM told from Matroska by its declared
    # document type, Q3 → provider rejection unchanged). The one remaining
    # marker above is a live-specification fact for technical research.
