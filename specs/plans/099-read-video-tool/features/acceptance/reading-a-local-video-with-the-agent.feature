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

    Example: A Gemini model is shown a WebM recording as WebM
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "talk.webm" that is a small WebM video
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "a person speaking"
      When the operator starts tellme with the prompt "Summarise talk.webm"
      And the model asks to read the video file "talk.webm"
      Then the request carried the video file "talk.webm"
      And the video was attached as a "video/webm" video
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

    Example: A Gemini model declared for video is offered the video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And tellme exits successfully

    Example: The tool-usage report always lists the read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      When the operator asks tellme for the tool-usage report
      Then the report lists the read-video tool
      And tellme exits successfully

  Rule: A video past the selected provider's size limit is refused before it is sent, naming that limit

    Example: A video past every limit is refused on the OpenAI-compatible provider, naming 32 MiB
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "long.mp4" that is larger than every video size limit
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What happens in long.mp4?"
      And the model asks to read the video file "long.mp4"
      Then the tool result reported the video is too large for the 32 MiB limit
      And the request carried no video
      And tellme exits successfully

    # The Gemini limit (14 MiB, decision D4) was checked against the live Gemini/Vertex specifications in
    # technical research: the video part fits every documented bound (ADR 0069). Naming the figure in the
    # refusal (decision R-3) is what shows each provider applies its own limit, not one shared number.
    Example: A Gemini model has its own, smaller limit, naming 14 MiB
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "medium.mp4" that is larger than the Gemini size limit but within the other provider's limit
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What happens in medium.mp4?"
      And the model asks to read the video file "medium.mp4"
      Then the tool result reported the video is too large for the 14 MiB limit
      And the request carried no video
      And tellme exits successfully

  Rule: A file that is not a supported video is refused, naming what was found

    Scenario Outline: A <content> file is refused, whatever it is called
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a file "<file>" whose content is <content>
      And a configured provider "screen" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What is in <file>?"
      And the model asks to read the video file "<file>"
      Then the tool result reported the content is not a supported video
      And the refusal named what it found as "<found>"
      And the request carried no video
      And tellme exits successfully

      Examples:
        | file        | content                          | found                                  |
        | shot.mp4    | a PNG picture                    | a picture                              |
        | notes.webm  | plain text                       | unknown content                        |
        | movie.webm  | a Matroska video                 | a Matroska video                       |
        | old.mp4     | an AVI video                     | an AVI video                           |
        | photo.mp4   | a HEIC picture                   | an MP4-family file with no video track |
        | song.mp4    | sound only, in the MP4 family    | an MP4-family file with no video track |
        | voice.webm  | sound only, in the WebM format   | a WebM file with no video track        |

    Example: A Gemini model is spared a file that is not a video, too
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a file "movie.webm" whose content is a Matroska video
      And a configured Gemini provider "lens" that can take videos and whose endpoint records the request then answers "ok"
      When the operator starts tellme with the prompt "What is in movie.webm?"
      And the model asks to read the video file "movie.webm"
      Then the tool result reported the content is not a supported video
      And the request carried no video
      And tellme exits successfully

  Rule: Pictures and videos read in the same step travel together, in call order, after the step's tool results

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

    Example: A Gemini model is shown a picture and a video read in one step
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds an image file "frame.png" that is a small PNG picture
      And the workspace holds a video file "clip.mp4" that is a small MP4 video
      And a configured Gemini provider "lens" that can take images and videos and whose endpoint records the request then answers "the frame is from the clip"
      When the operator starts tellme with the prompt "Is frame.png taken from clip.mp4?"
      And the model asks, in one step, to read the image file "frame.png" and then the video file "clip.mp4"
      Then the request carried the picture "frame.png" and then the video "clip.mp4", in that order, together after the step's tool results
      And tellme exits successfully

  Rule: A turn without a video is untouched

    Example: A model that can take videos answers a plain prompt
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

  # Delivery-protection note — not a Rule (every Rule carries at least one Example; the round-063
  # RF-063-10 convention). Whether a real video-reading model accepts the file cannot be asked through the
  # built binary alone. The carriers are the Examples above — the fake endpoints record the bytes that
  # reached the request, the offered tools, and the loud refusals — plus hermetic unit pins designed to fail
  # if the video serialization is removed or the picture/video labels are swapped.
  #
  # Not expressed here, by design (unit pins at the implementation layer; spec FR-012, NFR-002, NFR-004,
  # EC-001, EC-004, EC-005, EC-006, EC-009, EC-010):
  #   - the pre-flight payload estimate counts a video by its size, exactly as a picture (clarify Q1);
  #   - picture-only and text-only requests are byte-for-byte what they were;
  #   - a video is never saved into the session history;
  #   - the size limit is inclusive at the boundary, on both providers;
  #   - an empty or unreadable file; a reason-less request for the tool; a stale request for the tool after
  #     the provider stopped declaring video; a legacy QuickTime file without a leading `ftyp`; a file both too
  #     large and not a video (the size refusal wins).
  #
  # Every operator decision is closed (D1–D4 on the issue; Q1–Q3 in clarify; R-2 and R-3 on the PR #213
  # review). No `# [need clarification]` marker remains.
